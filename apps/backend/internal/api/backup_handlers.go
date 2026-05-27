package api

import (
	"net/http"
	"strings"
	"time"

	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/jobs"
	"backup-forge-orchestrator/internal/storage"
)

func (s *Server) createBackup(w http.ResponseWriter, r *http.Request) {
	job, err := s.Jobs.CreateManualBackup(r.Context(), chiURL(r, "id"))
	if err == jobs.ErrConcurrencyLimit {
		writeError(w, http.StatusConflict, "conflict", "Maximum concurrent backups reached")
		return
	}
	if err != nil {
		if job.ID != "" {
			writeJSON(w, 202, job)
			return
		}
		writeError(w, 500, "internal_error", "Could not create backup")
		return
	}
	writeJSON(w, 201, job)
}

func (s *Server) listDeploymentBackups(w http.ResponseWriter, r *http.Request) {
	var items []db.BackupJob
	s.DB.Where("deployment_id = ?", chiURL(r, "id")).Order("created_at desc").Find(&items)
	writeJSON(w, 200, backupsWithArtifacts(s, items))
}

func (s *Server) getBackup(w http.ResponseWriter, r *http.Request) {
	var item db.BackupJob
	if err := s.DB.First(&item, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Backup not found")
		return
	}
	writeJSON(w, 200, backupsWithArtifacts(s, []db.BackupJob{item})[0])
}

func (s *Server) listBackupLogs(w http.ResponseWriter, r *http.Request) {
	jobID := chiURL(r, "id")
	var job db.BackupJob
	if err := s.DB.Select("id").First(&job, "id = ?", jobID).Error; err != nil {
		writeError(w, 404, "not_found", "Backup not found")
		return
	}
	limit := s.Cfg.JobLogSQLiteLimit
	if limit <= 0 {
		limit = 500
	}
	var items []db.JobLog
	if err := s.DB.Where("job_id = ?", jobID).Order("created_at desc").Limit(limit).Find(&items).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not load backup logs")
		return
	}
	for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
		items[left], items[right] = items[right], items[left]
	}
	writeJSON(w, 200, items)
}

func (s *Server) downloadURL(w http.ResponseWriter, r *http.Request) {
	artifactType := r.URL.Query().Get("artifact_type")
	if artifactType == "" {
		artifactType = db.ArtifactBackupZip
	}
	if artifactType != db.ArtifactBackupZip && artifactType != db.ArtifactManifestJSON && artifactType != db.ArtifactLogsTxt {
		writeError(w, 400, "validation_failed", "Invalid artifact_type")
		return
	}
	var art db.BackupArtifact
	if err := s.DB.First(&art, "job_id = ? AND artifact_type = ?", chiURL(r, "id"), artifactType).Error; err != nil {
		writeError(w, 404, "not_found", "Artifact not found")
		return
	}
	url, exp, err := s.Storage.PresignedGet(r.Context(), art.ObjectKey, s.Cfg.S3PresignedURLTTL)
	if err != nil {
		writeError(w, 500, "internal_error", "Could not sign download URL")
		return
	}
	writeJSON(w, 200, map[string]any{"url": url, "expires_at": exp})
}

func (s *Server) cancelBackup(w http.ResponseWriter, r *http.Request) {
	var job db.BackupJob
	if err := s.DB.First(&job, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Backup not found")
		return
	}
	if jobs.IsTerminal(job.Status) {
		writeJSON(w, 200, job)
		return
	}
	if job.DockerContainerID != nil {
		_ = s.Jobs.Docker.StopContainer(r.Context(), *job.DockerContainerID, 10*time.Second)
		_ = s.Jobs.Docker.RemoveContainer(r.Context(), *job.DockerContainerID)
	}
	if err := s.Jobs.Transition(&job, db.JobCancelled); err != nil {
		writeError(w, 409, "conflict", err.Error())
		return
	}
	writeJSON(w, 200, job)
}

func expectedPrefixForJob(srv *Server, job db.BackupJob) string {
	var dep db.Deployment
	srv.DB.First(&dep, "id = ?", job.DeploymentID)
	at := job.CreatedAt
	if job.StartedAt != nil {
		at = *job.StartedAt
	}
	return storage.BuildPrefix(srv.Cfg.S3Prefix, dep.ProjectID, dep.ID, job.ID, at)
}

func validSHA(v string) bool {
	if len(v) != 64 {
		return false
	}
	return strings.IndexFunc(v, func(r rune) bool { return !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) }) == -1
}

type backupWithArtifacts struct {
	db.BackupJob
	Artifacts []db.BackupArtifact `json:"Artifacts"`
}

func backupsWithArtifacts(s *Server, jobs []db.BackupJob) []backupWithArtifacts {
	response := make([]backupWithArtifacts, len(jobs))
	if len(jobs) == 0 {
		return response
	}
	jobIDs := make([]string, 0, len(jobs))
	for index, job := range jobs {
		response[index] = backupWithArtifacts{BackupJob: job, Artifacts: []db.BackupArtifact{}}
		jobIDs = append(jobIDs, job.ID)
	}
	var artifacts []db.BackupArtifact
	s.DB.Where("job_id IN ?", jobIDs).Order("created_at asc").Find(&artifacts)
	byJob := make(map[string][]db.BackupArtifact, len(jobs))
	for _, artifact := range artifacts {
		byJob[artifact.JobID] = append(byJob[artifact.JobID], artifact)
	}
	for index := range response {
		response[index].Artifacts = byJob[response[index].ID]
		if response[index].Artifacts == nil {
			response[index].Artifacts = []db.BackupArtifact{}
		}
	}
	return response
}
