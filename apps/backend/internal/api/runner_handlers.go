package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/jobs"
	"backup-forge-orchestrator/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type artifactRequest struct {
	ArtifactType string `json:"artifact_type"`
	Provider     string `json:"provider"`
	Endpoint     string `json:"endpoint"`
	Bucket       string `json:"bucket"`
	ObjectKey    string `json:"object_key"`
	SizeBytes    int64  `json:"size_bytes"`
	SHA256       string `json:"sha256"`
	ContentType  string `json:"content_type"`
}

func (s *Server) authenticateRunner(w http.ResponseWriter, r *http.Request) (db.BackupJob, db.RunnerToken, bool) {
	if !s.allowRateLimit(w, r, s.runnerJobRateLimit(), runnerRateLimitKey(r)) {
		return db.BackupJob{}, db.RunnerToken{}, false
	}
	jobID := chiURL(r, "id")
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	rt, err := jobs.ValidateRunnerToken(s.DB, jobID, token)
	if err != nil {
		writeError(w, 401, "unauthorized", "Invalid runner token")
		return db.BackupJob{}, db.RunnerToken{}, false
	}
	var job db.BackupJob
	if err := s.DB.First(&job, "id = ?", jobID).Error; err != nil || jobs.IsTerminal(job.Status) {
		writeError(w, 409, "conflict", "Job is not active")
		return db.BackupJob{}, db.RunnerToken{}, false
	}
	return job, rt, true
}

func (s *Server) runnerProgress(w http.ResponseWriter, r *http.Request) {
	job, _, ok := s.authenticateRunner(w, r)
	if !ok {
		return
	}
	var req struct{ Status, Message string }
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	req.Message = s.Jobs.LimitLogMessage(req.Message)
	eventStatus := req.Status
	if req.Status != "" && req.Status != job.Status {
		if err := s.Jobs.Transition(&job, req.Status); err != nil {
			eventStatus = ""
			s.Jobs.RecordLog(job.ID, "warn", "Ignored runner status transition "+job.Status+" -> "+req.Status+": "+err.Error())
		}
	}
	s.Events.Publish("backup_job.progress", map[string]any{"job_id": job.ID, "status": eventStatus, "message": req.Message})
	if strings.TrimSpace(req.Message) != "" {
		message := req.Message
		if req.Status != "" {
			message = req.Status + ": " + req.Message
		}
		s.Jobs.RecordLog(job.ID, "info", message)
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) runnerLogs(w http.ResponseWriter, r *http.Request) {
	job, _, ok := s.authenticateRunner(w, r)
	if !ok {
		return
	}
	var req struct{ Level, Message string }
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if req.Level == "" {
		req.Level = "info"
	}
	s.Jobs.RecordLog(job.ID, jobs.NormalizeLogLevel(req.Level), req.Message)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) runnerComplete(w http.ResponseWriter, r *http.Request) {
	job, rt, ok := s.authenticateRunner(w, r)
	if !ok {
		return
	}
	var req struct {
		Artifacts []artifactRequest `json:"artifacts"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if len(req.Artifacts) == 0 {
		writeError(w, 400, "bad_request", "Artifacts are required")
		return
	}
	prefix := expectedPrefixForJob(s, job)
	now := time.Now().UTC()
	artifacts := make([]db.BackupArtifact, 0, len(req.Artifacts))
	for _, a := range req.Artifacts {
		if a.ArtifactType != db.ArtifactBackupZip && a.ArtifactType != db.ArtifactManifestJSON && a.ArtifactType != db.ArtifactLogsTxt {
			writeError(w, 400, "validation_failed", "Invalid artifact_type")
			return
		}
		if a.SizeBytes <= 0 || !validSHA(a.SHA256) || storage.ValidateArtifact(s.Cfg, a.ObjectKey, a.Bucket, prefix) != nil {
			writeError(w, 400, "validation_failed", "Invalid artifact metadata")
			return
		}
		endpoint := a.Endpoint
		artifacts = append(artifacts, db.BackupArtifact{ID: uuid.NewString(), JobID: job.ID, ArtifactType: a.ArtifactType, Provider: defaultString(a.Provider, "s3"), Endpoint: &endpoint, Bucket: a.Bucket, ObjectKey: a.ObjectKey, SizeBytes: a.SizeBytes, SHA256: a.SHA256, ContentType: defaultString(a.ContentType, "application/octet-stream"), CreatedAt: now})
	}

	var completed db.BackupJob
	savedArtifacts := make([]db.BackupArtifact, 0, len(artifacts))
	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		var current db.BackupJob
		if err := tx.First(&current, "id = ?", job.ID).Error; err != nil {
			return err
		}
		if jobs.IsTerminal(current.Status) {
			return errRunnerJobNotActive
		}
		for _, art := range artifacts {
			saved, err := saveBackupArtifact(tx, art)
			if err != nil {
				return err
			}
			savedArtifacts = append(savedArtifacts, saved)
		}
		if err := tx.Model(&current).Updates(map[string]any{"status": db.JobCompleted, "finished_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Model(&rt).Updates(map[string]any{"used_at": now, "revoked_at": now}).Error; err != nil {
			return err
		}
		current.Status = db.JobCompleted
		current.FinishedAt = &now
		current.UpdatedAt = now
		completed = current
		return nil
	}); err != nil {
		if errors.Is(err, errRunnerJobNotActive) {
			writeError(w, 409, "conflict", "Job is not active")
			return
		}
		writeError(w, 500, "internal_error", "Could not complete backup")
		return
	}
	for _, art := range savedArtifacts {
		s.Events.Publish("artifact.created", art)
	}
	s.Jobs.RecordLog(job.ID, "info", "Backup completed successfully")
	if job.DockerContainerID != nil {
		_ = s.Jobs.Docker.RemoveContainer(r.Context(), *job.DockerContainerID)
	}
	s.Events.Publish("backup_job.completed", completed)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) runnerFail(w http.ResponseWriter, r *http.Request) {
	job, rt, ok := s.authenticateRunner(w, r)
	if !ok {
		return
	}
	var req struct {
		ErrorMessage string `json:"error_message"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	msg := req.ErrorMessage
	now := time.Now().UTC()
	s.DB.Model(&job).Updates(map[string]any{"error_message": msg})
	job.ErrorMessage = &msg
	s.Jobs.RecordLog(job.ID, "error", msg)
	_ = s.Jobs.Transition(&job, db.JobFailed)
	s.DB.Model(&rt).Updates(map[string]any{"used_at": now, "revoked_at": now})
	notification := db.NotificationEvent{ID: uuid.NewString(), Type: "backup_failed", Status: "pending", Recipient: "admin", Subject: "Backup failed", Body: msg, NextAttemptAt: now, CreatedAt: now}
	s.DB.Create(&notification)
	s.Events.Publish("notification.created", notification)
	if job.DockerContainerID != nil && !s.Cfg.KeepFailedContainers {
		_ = s.Jobs.Docker.RemoveContainer(r.Context(), *job.DockerContainerID)
	}
	s.Events.Publish("backup_job.failed", job)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

var errRunnerJobNotActive = errors.New("runner job is not active")

func saveBackupArtifact(tx *gorm.DB, art db.BackupArtifact) (db.BackupArtifact, error) {
	var existing db.BackupArtifact
	err := tx.Where("job_id = ? AND artifact_type = ?", art.JobID, art.ArtifactType).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return art, tx.Create(&art).Error
	}
	if err != nil {
		return db.BackupArtifact{}, err
	}
	updates := map[string]any{
		"provider":     art.Provider,
		"endpoint":     art.Endpoint,
		"bucket":       art.Bucket,
		"object_key":   art.ObjectKey,
		"size_bytes":   art.SizeBytes,
		"sha256":       art.SHA256,
		"content_type": art.ContentType,
	}
	if err := tx.Model(&existing).Updates(updates).Error; err != nil {
		return db.BackupArtifact{}, err
	}
	existing.Provider = art.Provider
	existing.Endpoint = art.Endpoint
	existing.Bucket = art.Bucket
	existing.ObjectKey = art.ObjectKey
	existing.SizeBytes = art.SizeBytes
	existing.SHA256 = art.SHA256
	existing.ContentType = art.ContentType
	return existing, nil
}
