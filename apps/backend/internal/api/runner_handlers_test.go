package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/dockerexec"
	"backup-forge-orchestrator/internal/events"
	"backup-forge-orchestrator/internal/jobs"
	"backup-forge-orchestrator/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestRunnerCompleteCompletesPreparingJobWithArtifacts(t *testing.T) {
	gdb := openAPITestDB(t)
	cfg := apiTestConfig()
	project := createAPITestProject(t, gdb)
	deployment := createAPITestDeployment(t, gdb, project.ID)
	startedAt := time.Date(2026, 5, 27, 6, 0, 0, 0, time.UTC)
	job := createAPITestJob(t, gdb, deployment.ID, db.JobPreparing, startedAt)
	token, err := jobs.CreateRunnerToken(gdb, job.ID, time.Hour)
	if err != nil {
		t.Fatalf("create runner token: %v", err)
	}
	prefix := storage.BuildPrefix(cfg.S3Prefix, project.ID, deployment.ID, job.ID, startedAt)
	body := map[string]any{
		"artifacts": []artifactRequest{
			apiTestArtifact(db.ArtifactBackupZip, prefix+"/backup.zip", "application/zip", 2048),
			apiTestArtifact(db.ArtifactManifestJSON, prefix+"/manifest.json", "application/json", 128),
			apiTestArtifact(db.ArtifactLogsTxt, prefix+"/logs.txt", "text/plain", 64),
		},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	broker := events.NewBroker()
	srv := &Server{
		DB:     gdb,
		Cfg:    cfg,
		Events: broker,
		Jobs: jobs.Service{
			DB:     gdb,
			Cfg:    cfg,
			Docker: &dockerexec.MockExecutor{},
			Events: broker,
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/runner/jobs/"+job.ID+"/complete", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var stored db.BackupJob
	if err := gdb.First(&stored, "id = ?", job.ID).Error; err != nil {
		t.Fatalf("load job: %v", err)
	}
	if stored.Status != db.JobCompleted {
		t.Fatalf("expected completed job, got %q", stored.Status)
	}
	if stored.FinishedAt == nil {
		t.Fatal("expected FinishedAt to be set")
	}
	var count int64
	if err := gdb.Model(&db.BackupArtifact{}).Where("job_id = ?", job.ID).Count(&count).Error; err != nil {
		t.Fatalf("count artifacts: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected 3 artifacts, got %d", count)
	}
	var runnerToken db.RunnerToken
	if err := gdb.First(&runnerToken, "job_id = ?", job.ID).Error; err != nil {
		t.Fatalf("load runner token: %v", err)
	}
	if runnerToken.UsedAt == nil {
		t.Fatal("expected runner token to be marked used")
	}
	if runnerToken.RevokedAt == nil {
		t.Fatal("expected runner token to be revoked")
	}
	if _, err := jobs.ValidateRunnerToken(gdb, job.ID, token); err == nil {
		t.Fatal("expected completed runner token to be invalid")
	}
}

func TestRunnerCallbacksRateLimitByJobAndToken(t *testing.T) {
	gdb := openAPITestDB(t)
	cfg := apiTestConfig()
	cfg.RunnerJobRateLimitPerMinute = 1
	cfg.RateLimitProgressiveBaseSeconds = 1
	project := createAPITestProject(t, gdb)
	deployment := createAPITestDeployment(t, gdb, project.ID)
	job := createAPITestJob(t, gdb, deployment.ID, db.JobPreparing, time.Now().UTC())
	token, err := jobs.CreateRunnerToken(gdb, job.ID, time.Hour)
	if err != nil {
		t.Fatalf("create runner token: %v", err)
	}
	broker := events.NewBroker()
	srv := &Server{
		DB:     gdb,
		Cfg:    cfg,
		Events: broker,
		Jobs: jobs.Service{
			DB:     gdb,
			Cfg:    cfg,
			Docker: &dockerexec.MockExecutor{},
			Events: broker,
		},
	}
	router := NewRouter(srv)

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/runner/jobs/"+job.ID+"/logs", bytes.NewBufferString(`{"level":"info","message":"hello"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if i == 0 && rec.Code != http.StatusOK {
			t.Fatalf("expected first runner callback to succeed, got %d: %s", rec.Code, rec.Body.String())
		}
		if i == 1 {
			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("expected second runner callback to be rate limited, got %d: %s", rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Retry-After") == "" {
				t.Fatal("expected Retry-After header")
			}
		}
	}
}

func TestRunnerCallbackRejectsUsedTokenForActiveJob(t *testing.T) {
	gdb := openAPITestDB(t)
	cfg := apiTestConfig()
	project := createAPITestProject(t, gdb)
	deployment := createAPITestDeployment(t, gdb, project.ID)
	job := createAPITestJob(t, gdb, deployment.ID, db.JobPreparing, time.Now().UTC())
	token, err := jobs.CreateRunnerToken(gdb, job.ID, time.Hour)
	if err != nil {
		t.Fatalf("create runner token: %v", err)
	}
	usedAt := time.Now().UTC()
	if err := gdb.Model(&db.RunnerToken{}).Where("job_id = ?", job.ID).Update("used_at", usedAt).Error; err != nil {
		t.Fatalf("mark runner token used: %v", err)
	}
	srv := newRunnerTestServer(gdb, cfg)
	req := httptest.NewRequest(http.MethodPost, "/api/runner/jobs/"+job.ID+"/logs", bytes.NewBufferString(`{"level":"info","message":"hello"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected used token to be rejected, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRunnerLogsNormalizeLevelAndLimitMessageSize(t *testing.T) {
	gdb := openAPITestDB(t)
	cfg := apiTestConfig()
	cfg.JobLogMessageMaxBytes = 32
	project := createAPITestProject(t, gdb)
	deployment := createAPITestDeployment(t, gdb, project.ID)
	job := createAPITestJob(t, gdb, deployment.ID, db.JobPreparing, time.Now().UTC())
	token, err := jobs.CreateRunnerToken(gdb, job.ID, time.Hour)
	if err != nil {
		t.Fatalf("create runner token: %v", err)
	}
	srv := newRunnerTestServer(gdb, cfg)
	payload, err := json.Marshal(map[string]string{
		"level":   "verbose",
		"message": strings.Repeat("a", 64),
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/runner/jobs/"+job.ID+"/logs", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected logs callback to succeed, got %d: %s", rec.Code, rec.Body.String())
	}
	var stored db.JobLog
	if err := gdb.First(&stored, "job_id = ?", job.ID).Error; err != nil {
		t.Fatalf("load job log: %v", err)
	}
	if stored.Level != "info" {
		t.Fatalf("expected invalid level to normalize to info, got %q", stored.Level)
	}
	if len(stored.Message) > cfg.JobLogMessageMaxBytes {
		t.Fatalf("expected message to be truncated to %d bytes, got %d", cfg.JobLogMessageMaxBytes, len(stored.Message))
	}
	if !strings.Contains(stored.Message, "truncated") {
		t.Fatalf("expected truncation marker, got %q", stored.Message)
	}
}

func apiTestArtifact(artifactType, key, contentType string, size int64) artifactRequest {
	return artifactRequest{
		ArtifactType: artifactType,
		Provider:     "s3",
		Bucket:       "backups",
		ObjectKey:    key,
		SizeBytes:    size,
		SHA256:       strings.Repeat("a", 64),
		ContentType:  contentType,
	}
}

func openAPITestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := db.Open(filepath.Join(t.TempDir(), "backupforge.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return gdb
}

func apiTestConfig() config.Config {
	return config.Config{
		PublicBaseURL:                     "http://localhost:8080",
		RunnerImage:                       "runner:test",
		BackupJobTimeout:                  time.Minute,
		MaxConcurrentBackups:              2,
		MaxConcurrentBackupsPerDeployment: 1,
		S3Endpoint:                        "http://localhost:9000",
		S3Region:                          "us-east-1",
		S3Bucket:                          "backups",
		S3ForcePathStyle:                  true,
		JobLogSQLiteLimit:                 500,
		JobLogMessageMaxBytes:             8192,
	}
}

func newRunnerTestServer(gdb *gorm.DB, cfg config.Config) *Server {
	broker := events.NewBroker()
	return &Server{
		DB:     gdb,
		Cfg:    cfg,
		Events: broker,
		Jobs: jobs.Service{
			DB:     gdb,
			Cfg:    cfg,
			Docker: &dockerexec.MockExecutor{},
			Events: broker,
		},
	}
}

func createAPITestProject(t *testing.T, gdb *gorm.DB) db.Project {
	t.Helper()
	now := time.Now().UTC()
	project := db.Project{ID: uuid.NewString(), Name: "Project", CreatedAt: now, UpdatedAt: now}
	if err := gdb.Create(&project).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func createAPITestDeployment(t *testing.T, gdb *gorm.DB, projectID string) db.Deployment {
	t.Helper()
	now := time.Now().UTC()
	deployment := db.Deployment{ID: uuid.NewString(), ProjectID: projectID, Name: "Deployment", Kind: "convex_cloud", CreatedAt: now, UpdatedAt: now}
	if err := gdb.Create(&deployment).Error; err != nil {
		t.Fatalf("create deployment: %v", err)
	}
	return deployment
}

func createAPITestJob(t *testing.T, gdb *gorm.DB, deploymentID, status string, startedAt time.Time) db.BackupJob {
	t.Helper()
	createdAt := startedAt.Add(-time.Second)
	job := db.BackupJob{ID: uuid.NewString(), DeploymentID: deploymentID, Source: "manual", Status: status, Attempt: 1, MaxAttempts: 3, StartedAt: &startedAt, CreatedAt: createdAt, UpdatedAt: startedAt}
	if err := gdb.Create(&job).Error; err != nil {
		t.Fatalf("create job: %v", err)
	}
	return job
}
