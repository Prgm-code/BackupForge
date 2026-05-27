package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/dockerexec"
	"backup-forge-orchestrator/internal/events"
	"backup-forge-orchestrator/internal/secrets"
	"backup-forge-orchestrator/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrConcurrencyLimit = errors.New("maximum concurrent backups reached")

type Service struct {
	DB       *gorm.DB
	Cfg      config.Config
	Docker   dockerexec.Executor
	Events   *events.Broker
	Secrets  secrets.Service
}

func (s Service) CreateManualBackup(ctx context.Context, deploymentID string) (db.BackupJob, error) {
	if ok, err := s.HasCapacity(deploymentID, 1); err != nil {
		return db.BackupJob{}, err
	} else if !ok {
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
		return db.BackupJob{}, err
	}
	s.Events.Publish("backup_job.created", job)
	if err := s.Launch(ctx, job.ID); err != nil {
		return job, err
	}
	return job, nil
}

func (s Service) HasCapacity(deploymentID string, policyLimit int) (bool, error) {
	var global int64
	if err := s.DB.Model(&db.BackupJob{}).Where("status IN ?", ActiveStates()).Count(&global).Error; err != nil {
		return false, err
	}
	if int(global) >= s.Cfg.MaxConcurrentBackups {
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
	return int(perDeployment) < limit, nil
}

func (s Service) Launch(ctx context.Context, jobID string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var job db.BackupJob
		if err := tx.Preload("Deployment.Project").First(&job, "id = ?", jobID).Error; err != nil {
			return err
		}
		if job.Status != db.JobQueued {
			return fmt.Errorf("job is not queued")
		}
		now := time.Now().UTC()
		if err := tx.Model(&job).Updates(map[string]any{"status": db.JobClaimed, "started_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		token, err := CreateRunnerToken(tx, job.ID, s.Cfg.BackupJobTimeout+5*time.Minute)
		if err != nil {
			return err
		}
		adminKey := ""
		if job.Deployment.CredentialRef != nil && s.Cfg.SecretsEncryptionKey != "" {
			adminKey, _ = s.Secrets.Resolve(*job.Deployment.CredentialRef)
		}
		prefix := storage.BuildPrefix(s.Cfg.S3Prefix, job.Deployment.ProjectID, job.DeploymentID, job.ID, now)
		env := map[string]string{
			"JOB_ID":                         job.ID,
			"SERVER_URL":                     s.Cfg.PublicBaseURL,
			"RUNNER_TOKEN":                   token,
			"CONVEX_SELF_HOSTED_URL":         deref(job.Deployment.ConvexURL),
			"CONVEX_SELF_HOSTED_ADMIN_KEY":   adminKey,
			"INCLUDE_FILE_STORAGE":           fmt.Sprintf("%t", job.Deployment.IncludeFileStorage),
			"S3_ENDPOINT":                    s.Cfg.S3Endpoint,
			"S3_REGION":                      s.Cfg.S3Region,
			"S3_BUCKET":                      s.Cfg.S3Bucket,
			"S3_PREFIX":                      prefix,
			"S3_ACCESS_KEY_ID":               s.Cfg.S3AccessKeyID,
			"S3_SECRET_ACCESS_KEY":           s.Cfg.S3SecretAccessKey,
			"S3_FORCE_PATH_STYLE":            fmt.Sprintf("%t", s.Cfg.S3ForcePathStyle),
		}
		res, err := s.Docker.StartRunner(ctx, dockerexec.StartRunnerRequest{
			JobID: job.ID, Image: s.Cfg.RunnerImage, Env: env, Timeout: s.Cfg.BackupJobTimeout, MemoryBytes: 512 * 1024 * 1024, NanoCPUs: 1_000_000_000,
		})
		if err != nil {
			return err
		}
		return tx.Model(&job).Updates(map[string]any{"status": db.JobPreparing, "docker_container_id": res.ContainerID, "updated_at": time.Now().UTC()}).Error
	})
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
	job.Status = next
	s.Events.Publish("backup_job.updated", job)
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
