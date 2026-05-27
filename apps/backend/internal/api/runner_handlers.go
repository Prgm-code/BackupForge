package api

import (
	"net/http"
	"strings"
	"time"

	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/jobs"
	"backup-forge-orchestrator/internal/storage"
	"github.com/google/uuid"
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
		writeError(w, 400, "bad_request", "Invalid JSON")
		return
	}
	if req.Status != "" && req.Status != job.Status {
		_ = s.Jobs.Transition(&job, req.Status)
	}
	s.Events.Publish("backup_job.progress", map[string]any{"job_id": job.ID, "status": req.Status, "message": req.Message})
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
		writeError(w, 400, "bad_request", "Invalid JSON")
		return
	}
	if req.Level == "" {
		req.Level = "info"
	}
	s.Jobs.RecordLog(job.ID, req.Level, req.Message)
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
	if err := decodeJSON(r, &req); err != nil || len(req.Artifacts) == 0 {
		writeError(w, 400, "bad_request", "Artifacts are required")
		return
	}
	prefix := expectedPrefixForJob(s, job)
	now := time.Now().UTC()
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
		art := db.BackupArtifact{ID: uuid.NewString(), JobID: job.ID, ArtifactType: a.ArtifactType, Provider: defaultString(a.Provider, "s3"), Endpoint: &endpoint, Bucket: a.Bucket, ObjectKey: a.ObjectKey, SizeBytes: a.SizeBytes, SHA256: a.SHA256, ContentType: defaultString(a.ContentType, "application/octet-stream"), CreatedAt: now}
		if err := s.DB.Create(&art).Error; err != nil {
			writeError(w, 500, "internal_error", "Could not save artifact")
			return
		}
		s.Events.Publish("artifact.created", art)
	}
	if err := s.Jobs.Transition(&job, db.JobCompleted); err != nil {
		writeError(w, 409, "conflict", err.Error())
		return
	}
	s.DB.Model(&rt).Update("used_at", now)
	s.Jobs.RecordLog(job.ID, "info", "Backup completed successfully")
	if job.DockerContainerID != nil {
		_ = s.Jobs.Docker.RemoveContainer(r.Context(), *job.DockerContainerID)
	}
	s.Events.Publish("backup_job.completed", job)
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
		writeError(w, 400, "bad_request", "Invalid JSON")
		return
	}
	msg := req.ErrorMessage
	now := time.Now().UTC()
	s.DB.Model(&job).Updates(map[string]any{"error_message": msg})
	job.ErrorMessage = &msg
	s.Jobs.RecordLog(job.ID, "error", msg)
	_ = s.Jobs.Transition(&job, db.JobFailed)
	s.DB.Model(&rt).Update("used_at", now)
	notification := db.NotificationEvent{ID: uuid.NewString(), Type: "backup_failed", Status: "pending", Recipient: "admin", Subject: "Backup failed", Body: msg, NextAttemptAt: now, CreatedAt: now}
	s.DB.Create(&notification)
	s.Events.Publish("notification.created", notification)
	if job.DockerContainerID != nil && !s.Cfg.KeepFailedContainers {
		_ = s.Jobs.Docker.RemoveContainer(r.Context(), *job.DockerContainerID)
	}
	s.Events.Publish("backup_job.failed", job)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
