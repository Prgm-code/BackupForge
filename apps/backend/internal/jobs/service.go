package jobs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/dockerexec"
	"backup-forge-orchestrator/internal/events"
	"backup-forge-orchestrator/internal/netpolicy"
	"backup-forge-orchestrator/internal/secrets"
	"backup-forge-orchestrator/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrConcurrencyLimit = errors.New("maximum concurrent backups reached")

type Service struct {
	DB      *gorm.DB
	Cfg     config.Config
	Docker  dockerexec.Executor
	Events  *events.Broker
	Secrets secrets.Service
}

func (s Service) CreateManualBackup(ctx context.Context, deploymentID string) (db.BackupJob, error) {
	log.Printf("[jobs]\n  action  : manual_backup.create\n  step    : capacity.check\n  deploy  : %s", deploymentID)
	if ok, err := s.HasCapacity(deploymentID, 1); err != nil {
		log.Printf("[jobs]\n  action  : manual_backup.create\n  step    : capacity.error\n  deploy  : %s\n  error   : %v", deploymentID, err)
		return db.BackupJob{}, err
	} else if !ok {
		log.Printf("[jobs]\n  action  : manual_backup.create\n  step    : capacity.rejected\n  deploy  : %s", deploymentID)
		return db.BackupJob{}, ErrConcurrencyLimit
	}
	now := time.Now().UTC()
	job := db.BackupJob{
		ID:           uuid.NewString(),
		DeploymentID: deploymentID,
		Source:       "manual",
		Status:       db.JobQueued,
		Attempt:      1,
		MaxAttempts:  3,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.DB.Create(&job).Error; err != nil {
		log.Printf("[jobs]\n  action  : manual_backup.create\n  step    : db.create.error\n  deploy  : %s\n  error   : %v", deploymentID, err)
		return db.BackupJob{}, err
	}
	log.Printf("[jobs]\n  action  : manual_backup.create\n  step    : db.created\n  job     : %s\n  deploy  : %s\n  status  : %s", job.ID, deploymentID, job.Status)
	s.Events.Publish("backup_job.created", job)
	s.RecordLog(job.ID, "info", "Manual backup requested")
	if err := s.Launch(ctx, job.ID); err != nil {
		message := err.Error()
		now := time.Now().UTC()
		_ = s.DB.Model(&job).Updates(map[string]any{
			"status":        db.JobFailed,
			"error_message": &message,
			"finished_at":   now,
			"updated_at":    now,
		}).Error
		job.Status = db.JobFailed
		job.ErrorMessage = &message
		job.FinishedAt = &now
		s.RecordLog(job.ID, "error", "Backup launch failed: "+message)
		s.Events.Publish("backup_job.failed", job)
		log.Printf("[jobs]\n  action  : manual_backup.create\n  step    : launch.error\n  job     : %s\n  deploy  : %s\n  error   : %v", job.ID, deploymentID, err)
		return job, err
	}
	_ = s.DB.First(&job, "id = ?", job.ID).Error
	log.Printf("[jobs]\n  action  : manual_backup.create\n  step    : launch.started\n  job     : %s\n  deploy  : %s", job.ID, deploymentID)
	return job, nil
}

func (s Service) HasCapacity(deploymentID string, policyLimit int) (bool, error) {
	var global int64
	if err := s.DB.Model(&db.BackupJob{}).Where("status IN ?", ActiveStates()).Count(&global).Error; err != nil {
		return false, err
	}
	if int(global) >= s.Cfg.MaxConcurrentBackups {
		log.Printf("[jobs]\n  action  : capacity.check\n  result  : rejected_global\n  active  : %d\n  limit   : %d", global, s.Cfg.MaxConcurrentBackups)
		return false, nil
	}
	var perDeployment int64
	if err := s.DB.Model(&db.BackupJob{}).Where("deployment_id = ? AND status IN ?", deploymentID, ActiveStates()).Count(&perDeployment).Error; err != nil {
		return false, err
	}
	limit := s.Cfg.MaxConcurrentBackupsPerDeployment
	if policyLimit > 0 && policyLimit < limit {
		limit = policyLimit
	}
	ok := int(perDeployment) < limit
	log.Printf("[jobs]\n  action  : capacity.check\n  result  : %s\n  deploy  : %s\n  global  : %d/%d\n  deploy_active: %d/%d", capacityResult(ok), deploymentID, global, s.Cfg.MaxConcurrentBackups, perDeployment, limit)
	return ok, nil
}

func (s Service) Launch(ctx context.Context, jobID string) error {
	log.Printf("[jobs]\n  action  : backup.launch\n  step    : begin\n  job     : %s", jobID)
	var job db.BackupJob
	var token string
	var startedAt time.Time
	var convexURL string
	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Deployment.Project").First(&job, "id = ?", jobID).Error; err != nil {
			log.Printf("[jobs]\n  action  : backup.launch\n  step    : db.load.error\n  job     : %s\n  error   : %v", jobID, err)
			return err
		}
		if job.Status != db.JobQueued {
			log.Printf("[jobs]\n  action  : backup.launch\n  step    : status.rejected\n  job     : %s\n  status  : %s", job.ID, job.Status)
			return fmt.Errorf("job is not queued")
		}
		var err error
		convexURL, err = netpolicy.ValidateConvexURL(deref(job.Deployment.ConvexURL), s.Cfg)
		if err != nil {
			log.Printf("[jobs]\n  action  : backup.launch\n  step    : convex_url.rejected\n  job     : %s\n  error   : %v", job.ID, err)
			return err
		}
		startedAt = time.Now().UTC()
		if err := tx.Model(&job).Updates(map[string]any{"status": db.JobClaimed, "started_at": startedAt, "updated_at": startedAt}).Error; err != nil {
			log.Printf("[jobs]\n  action  : backup.launch\n  step    : status.claimed.error\n  job     : %s\n  error   : %v", job.ID, err)
			return err
		}
		nextToken, err := CreateRunnerToken(tx, job.ID, s.Cfg.BackupJobTimeout+5*time.Minute)
		if err != nil {
			log.Printf("[jobs]\n  action  : backup.launch\n  step    : runner_token.error\n  job     : %s\n  error   : %v", job.ID, err)
			return err
		}
		token = nextToken
		return nil
	}); err != nil {
		return err
	}

	job.Status = db.JobClaimed
	job.StartedAt = &startedAt
	s.Events.Publish("backup_job.updated", job)
	s.RecordLog(job.ID, "info", "Job claimed by local orchestrator")
	log.Printf("[jobs]\n  action  : backup.launch\n  step    : status.claimed\n  job     : %s\n  deploy  : %s", job.ID, job.DeploymentID)
	log.Printf("[jobs]\n  action  : backup.launch\n  step    : runner_token.created\n  job     : %s\n  ttl     : %s", job.ID, s.Cfg.BackupJobTimeout+5*time.Minute)

	adminKey := ""
	if job.Deployment.CredentialRef != nil && s.Cfg.SecretsEncryptionKey != "" {
		var err error
		adminKey, err = s.Secrets.Resolve(*job.Deployment.CredentialRef)
		if err != nil {
			log.Printf("[jobs]\n  action  : backup.launch\n  step    : secret.resolve.error\n  job     : %s\n  secret  : %s\n  error   : %v", job.ID, *job.Deployment.CredentialRef, err)
			s.RecordLog(job.ID, "error", "Could not load deployment credentials: "+err.Error())
			return err
		}
		s.RecordLog(job.ID, "info", "Deployment credentials loaded")
		log.Printf("[jobs]\n  action  : backup.launch\n  step    : secret.resolved\n  job     : %s\n  secret  : %s", job.ID, *job.Deployment.CredentialRef)
	}
	if job.Deployment.Kind == "self_hosted" && adminKey == "" {
		err := fmt.Errorf("deployment is missing a Convex admin key; edit the deployment and save the admin key before running a backup")
		s.RecordLog(job.ID, "error", err.Error())
		log.Printf("[jobs]\n  action  : backup.launch\n  step    : secret.missing\n  job     : %s\n  deploy  : %s", job.ID, job.DeploymentID)
		return err
	}
	prefix := storage.BuildPrefix(s.Cfg.S3Prefix, job.Deployment.ProjectID, job.DeploymentID, job.ID, startedAt)
	env := map[string]string{
		"JOB_ID":                       job.ID,
		"PROJECT_NAME":                 job.Deployment.Project.Name,
		"DEPLOYMENT_NAME":              job.Deployment.Name,
		"SERVER_URL":                   s.Cfg.PublicBaseURL,
		"RUNNER_TOKEN":                 token,
		"BACKUP_JOB_TIMEOUT_SECONDS":   fmt.Sprintf("%d", int(s.Cfg.BackupJobTimeout.Seconds())),
		"CONVEX_SELF_HOSTED_URL":       convexURL,
		"CONVEX_SELF_HOSTED_ADMIN_KEY": adminKey,
		"INCLUDE_FILE_STORAGE":         fmt.Sprintf("%t", job.Deployment.IncludeFileStorage),
		"S3_ENDPOINT":                  runnerReachableEndpoint(s.Cfg.S3Endpoint, s.Cfg.RunnerAllowHostGateway),
		"S3_REGION":                    s.Cfg.S3Region,
		"S3_BUCKET":                    s.Cfg.S3Bucket,
		"S3_PREFIX":                    prefix,
		"S3_ACCESS_KEY_ID":             s.Cfg.S3AccessKeyID,
		"S3_SECRET_ACCESS_KEY":         s.Cfg.S3SecretAccessKey,
		"S3_FORCE_PATH_STYLE":          fmt.Sprintf("%t", s.Cfg.S3ForcePathStyle),
	}
	log.Printf("[jobs]\n  action  : backup.launch\n  step    : docker.start.request\n  job     : %s\n  image   : %s\n  server  : %s\n  s3      : %s/%s\n  runner_s3: %s\n  prefix  : %s", job.ID, s.Cfg.RunnerImage, s.Cfg.PublicBaseURL, s.Cfg.S3Endpoint, s.Cfg.S3Bucket, env["S3_ENDPOINT"], prefix)
	s.RecordLog(job.ID, "info", fmt.Sprintf("Starting runner container with image %s", s.Cfg.RunnerImage))
	res, err := s.Docker.StartRunner(ctx, dockerexec.StartRunnerRequest{
		JobID: job.ID, Image: s.Cfg.RunnerImage, Env: env, Network: s.Cfg.RunnerNetwork, Timeout: s.Cfg.BackupJobTimeout, MemoryBytes: 512 * 1024 * 1024, NanoCPUs: 1_000_000_000, AllowHostGateway: s.Cfg.RunnerAllowHostGateway,
	})
	if err != nil {
		log.Printf("[jobs]\n  action  : backup.launch\n  step    : docker.start.error\n  job     : %s\n  error   : %v", job.ID, err)
		s.RecordLog(job.ID, "error", "Could not start runner container: "+err.Error())
		return err
	}
	prepareAt := time.Now().UTC()
	result := s.DB.Model(&db.BackupJob{}).
		Where("id = ? AND status = ?", job.ID, db.JobClaimed).
		Updates(map[string]any{"status": db.JobPreparing, "docker_container_id": res.ContainerID, "updated_at": prepareAt})
	if result.Error != nil {
		log.Printf("[jobs]\n  action  : backup.launch\n  step    : status.preparing.error\n  job     : %s\n  container: %s\n  error   : %v", job.ID, res.ContainerID, result.Error)
		s.RecordLog(job.ID, "error", "Runner container started but job update failed: "+result.Error.Error())
		return result.Error
	}
	if result.RowsAffected == 0 {
		if err := s.DB.Model(&db.BackupJob{}).Where("id = ?", job.ID).UpdateColumn("docker_container_id", res.ContainerID).Error; err != nil {
			log.Printf("[jobs]\n  action  : backup.launch\n  step    : container_id.update.error\n  job     : %s\n  container: %s\n  error   : %v", job.ID, res.ContainerID, err)
			s.RecordLog(job.ID, "error", "Runner container started but container id update failed: "+err.Error())
			return err
		}
		if err := s.DB.First(&job, "id = ?", job.ID).Error; err != nil {
			return err
		}
	} else {
		job.Status = db.JobPreparing
		job.DockerContainerID = &res.ContainerID
		job.UpdatedAt = prepareAt
	}
	s.Events.Publish("backup_job.updated", job)
	s.Events.Publish("backup_job.started", job)
	s.RecordLog(job.ID, "info", "Runner container started: "+shortID(res.ContainerID))
	log.Printf("[jobs]\n  action  : backup.launch\n  step    : docker.started\n  job     : %s\n  container: %s\n  status  : %s", job.ID, res.ContainerID, job.Status)
	return nil
}

func (s Service) RunTimeoutReaper(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	s.expireTimedOutAndLog(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.expireTimedOutAndLog(ctx)
		}
	}
}

func (s Service) expireTimedOutAndLog(ctx context.Context) {
	expired, err := s.ExpireTimedOut(ctx, time.Now().UTC())
	if err != nil {
		log.Printf("[jobs]\n  action  : timeout_reaper\n  result  : error\n  error   : %v", err)
		return
	}
	if expired > 0 {
		log.Printf("[jobs]\n  action  : timeout_reaper\n  result  : expired\n  jobs    : %d", expired)
	}
}

func (s Service) ExpireTimedOut(ctx context.Context, now time.Time) (int, error) {
	if s.Cfg.BackupJobTimeout <= 0 {
		return 0, nil
	}
	cutoff := now.Add(-s.Cfg.BackupJobTimeout)
	var candidates []db.BackupJob
	if err := s.DB.Where("status IN ? AND started_at IS NOT NULL AND started_at <= ?", ActiveStates(), cutoff).Find(&candidates).Error; err != nil {
		return 0, err
	}
	expired := 0
	for _, job := range candidates {
		message := fmt.Sprintf("Backup job timed out after %s", s.Cfg.BackupJobTimeout.Round(time.Second))
		result := s.DB.Model(&db.BackupJob{}).
			Where("id = ? AND status IN ?", job.ID, ActiveStates()).
			Updates(map[string]any{
				"status":        db.JobExpired,
				"error_message": &message,
				"finished_at":   now,
				"updated_at":    now,
			})
		if result.Error != nil {
			return expired, result.Error
		}
		if result.RowsAffected == 0 {
			continue
		}
		if err := RevokeRunnerTokensForJob(s.DB, job.ID, now); err != nil {
			return expired, err
		}
		job.Status = db.JobExpired
		job.ErrorMessage = &message
		job.FinishedAt = &now
		job.UpdatedAt = now
		s.RecordLog(job.ID, "error", message)
		s.stopTimedOutContainer(ctx, job)
		if s.Events != nil {
			s.Events.Publish("backup_job.expired", job)
		}
		expired++
	}
	return expired, nil
}

func (s Service) stopTimedOutContainer(ctx context.Context, job db.BackupJob) {
	if job.DockerContainerID == nil || s.Docker == nil {
		return
	}
	stopCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	containerID := *job.DockerContainerID
	if err := s.Docker.StopContainer(stopCtx, containerID, 10*time.Second); err != nil {
		log.Printf("[jobs]\n  action  : timeout_reaper\n  step    : docker.stop.error\n  job     : %s\n  container: %s\n  error   : %v", job.ID, containerID, err)
		s.RecordLog(job.ID, "warn", "Timed out runner container stop failed: "+err.Error())
	}
	if s.Cfg.KeepFailedContainers {
		return
	}
	if err := s.Docker.RemoveContainer(stopCtx, containerID); err != nil {
		log.Printf("[jobs]\n  action  : timeout_reaper\n  step    : docker.remove.error\n  job     : %s\n  container: %s\n  error   : %v", job.ID, containerID, err)
		s.RecordLog(job.ID, "warn", "Timed out runner container remove failed: "+err.Error())
	}
}

func (s Service) Transition(job *db.BackupJob, next string) error {
	if IsTerminal(job.Status) {
		return fmt.Errorf("job is terminal")
	}
	if !CanTransition(job.Status, next) && job.Status != next {
		return fmt.Errorf("invalid transition %s -> %s", job.Status, next)
	}
	now := time.Now().UTC()
	updates := map[string]any{"status": next, "updated_at": now}
	if IsTerminal(next) {
		updates["finished_at"] = now
	}
	if err := s.DB.Model(job).Updates(updates).Error; err != nil {
		return err
	}
	if IsTerminal(next) {
		if err := RevokeRunnerTokensForJob(s.DB, job.ID, now); err != nil {
			return err
		}
	}
	job.Status = next
	job.UpdatedAt = now
	if IsTerminal(next) {
		job.FinishedAt = &now
	}
	s.Events.Publish("backup_job.updated", job)
	switch next {
	case db.JobUploading:
		s.Events.Publish("backup_job.uploading", job)
	case db.JobVerifying:
		s.Events.Publish("backup_job.verifying", job)
	case db.JobCancelled:
		s.Events.Publish("backup_job.cancelled", job)
	case db.JobExpired:
		s.Events.Publish("backup_job.expired", job)
	}
	return nil
}

func (s Service) RecordLog(jobID, level, message string) {
	if jobID == "" || message == "" {
		return
	}
	level = NormalizeLogLevel(level)
	message = s.LimitLogMessage(message)
	var previous db.JobLog
	if err := s.DB.Where("job_id = ?", jobID).Order("created_at desc").First(&previous).Error; err == nil {
		if previous.Level == level && previous.Message == message {
			return
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[jobs]\n  action  : job_log.last\n  result  : error\n  job     : %s\n  error   : %v", jobID, err)
	}
	entry := db.JobLog{
		ID:        uuid.NewString(),
		JobID:     jobID,
		Level:     level,
		Message:   message,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.DB.Create(&entry).Error; err != nil {
		log.Printf("[jobs]\n  action  : job_log.create\n  result  : error\n  job     : %s\n  error   : %v", jobID, err)
		return
	}
	s.pruneJobLogs(jobID)
	if s.Events != nil {
		s.Events.Publish("backup_job.log", entry)
	}
	log.Printf("[jobs]\n  action  : job_log.create\n  result  : ok\n  job     : %s\n  level   : %s\n  message : %s", jobID, level, message)
}

func NormalizeLogLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug", "info", "warn", "error":
		return strings.ToLower(strings.TrimSpace(level))
	default:
		return "info"
	}
}

func (s Service) LimitLogMessage(message string) string {
	return limitLogMessage(message, s.Cfg.JobLogMessageMaxBytes)
}

func limitLogMessage(message string, maxBytes int) string {
	if maxBytes <= 0 {
		maxBytes = 8192
	}
	if len(message) <= maxBytes {
		return message
	}
	if maxBytes <= len("...[truncated]") {
		return truncateValidUTF8(message, maxBytes)
	}
	limit := maxBytes - len("...[truncated]")
	truncated := truncateValidUTF8(message, limit)
	return truncated + "...[truncated]"
}

func truncateValidUTF8(message string, maxBytes int) string {
	truncated := message[:maxBytes]
	for !utf8.ValidString(truncated) && len(truncated) > 0 {
		truncated = truncated[:len(truncated)-1]
	}
	return truncated
}

func (s Service) pruneJobLogs(jobID string) {
	if s.Cfg.JobLogSQLiteLimit <= 0 {
		return
	}
	if err := s.DB.Exec(
		`DELETE FROM job_logs
		 WHERE job_id = ?
		   AND id NOT IN (
		     SELECT id FROM job_logs
		     WHERE job_id = ?
		     ORDER BY created_at DESC
		     LIMIT ?
		   )`,
		jobID,
		jobID,
		s.Cfg.JobLogSQLiteLimit,
	).Error; err != nil {
		log.Printf("[jobs]\n  action  : job_log.prune\n  result  : error\n  job     : %s\n  error   : %v", jobID, err)
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func capacityResult(ok bool) string {
	if ok {
		return "accepted"
	}
	return "rejected_deployment"
}

func shortID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:12]
}

func runnerReachableEndpoint(endpoint string, allowHostGateway bool) string {
	if !allowHostGateway {
		return endpoint
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" {
		return endpoint
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		return endpoint
	}
	if port := parsed.Port(); port != "" {
		parsed.Host = net.JoinHostPort("host.docker.internal", port)
	} else {
		parsed.Host = "host.docker.internal"
	}
	return parsed.String()
}
