package jobs

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/dockerexec"
	"backup-forge-orchestrator/internal/events"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestLaunchDoesNotRegressRunnerProgress(t *testing.T) {
	gdb := openJobsTestDB(t)
	project := createJobsTestProject(t, gdb)
	deployment := createJobsTestDeployment(t, gdb, project.ID)
	job := createJobsTestJob(t, gdb, deployment.ID, db.JobQueued)

	var svc Service
	exec := progressDuringStartExecutor{onStart: func() {
		var current db.BackupJob
		if err := gdb.First(&current, "id = ?", job.ID).Error; err != nil {
			t.Fatalf("load job during start: %v", err)
		}
		if err := svc.Transition(&current, db.JobPreparing); err != nil {
			t.Fatalf("transition preparing during start: %v", err)
		}
		if err := svc.Transition(&current, db.JobExporting); err != nil {
			t.Fatalf("transition exporting during start: %v", err)
		}
	}}
	svc = Service{DB: gdb, Cfg: jobsTestConfig(), Docker: exec, Events: events.NewBroker()}

	if err := svc.Launch(context.Background(), job.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}

	var stored db.BackupJob
	if err := gdb.First(&stored, "id = ?", job.ID).Error; err != nil {
		t.Fatalf("load stored job: %v", err)
	}
	if stored.Status != db.JobExporting {
		t.Fatalf("expected status to remain exporting, got %q", stored.Status)
	}
	if stored.DockerContainerID == nil || *stored.DockerContainerID != "container-race" {
		t.Fatalf("expected container id to be persisted, got %#v", stored.DockerContainerID)
	}
}

func TestLaunchPassesProjectAndDeploymentNamesToRunner(t *testing.T) {
	gdb := openJobsTestDB(t)
	project := createJobsTestProject(t, gdb)
	deployment := createJobsTestDeployment(t, gdb, project.ID)
	job := createJobsTestJob(t, gdb, deployment.ID, db.JobQueued)
	exec := &dockerexec.MockExecutor{}
	svc := Service{DB: gdb, Cfg: jobsTestConfig(), Docker: exec, Events: events.NewBroker()}

	if err := svc.Launch(context.Background(), job.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}

	if len(exec.Started) != 1 {
		t.Fatalf("expected one runner start, got %d", len(exec.Started))
	}
	env := exec.Started[0].Env
	if env["PROJECT_NAME"] != project.Name {
		t.Fatalf("expected PROJECT_NAME %q, got %q", project.Name, env["PROJECT_NAME"])
	}
	if env["DEPLOYMENT_NAME"] != deployment.Name {
		t.Fatalf("expected DEPLOYMENT_NAME %q, got %q", deployment.Name, env["DEPLOYMENT_NAME"])
	}
	if env["BACKUP_JOB_TIMEOUT_SECONDS"] != "60" {
		t.Fatalf("expected BACKUP_JOB_TIMEOUT_SECONDS 60, got %q", env["BACKUP_JOB_TIMEOUT_SECONDS"])
	}
	if exec.Started[0].Timeout != time.Minute {
		t.Fatalf("expected runner timeout %s, got %s", time.Minute, exec.Started[0].Timeout)
	}
}

func TestLaunchRejectsUnsafeConvexURLBeforeStartingRunner(t *testing.T) {
	gdb := openJobsTestDB(t)
	project := createJobsTestProject(t, gdb)
	deployment := createJobsTestDeployment(t, gdb, project.ID)
	unsafeURL := "https://127.0.0.1:3210"
	if err := gdb.Model(&deployment).Update("convex_url", unsafeURL).Error; err != nil {
		t.Fatalf("update deployment: %v", err)
	}
	job := createJobsTestJob(t, gdb, deployment.ID, db.JobQueued)
	exec := &dockerexec.MockExecutor{}
	cfg := jobsTestConfig()
	svc := Service{DB: gdb, Cfg: cfg, Docker: exec, Events: events.NewBroker()}

	if err := svc.Launch(context.Background(), job.ID); err == nil {
		t.Fatal("expected unsafe convex_url to be rejected")
	}
	if len(exec.Started) != 0 {
		t.Fatalf("expected runner not to start, got %d starts", len(exec.Started))
	}
}

func TestLaunchRejectsSelfHostedDeploymentWithoutAdminKeyBeforeStartingRunner(t *testing.T) {
	gdb := openJobsTestDB(t)
	project := createJobsTestProject(t, gdb)
	deployment := createJobsTestDeployment(t, gdb, project.ID)
	if err := gdb.Model(&deployment).Updates(map[string]any{
		"kind":       "self_hosted",
		"convex_url": "https://backend.example.com",
	}).Error; err != nil {
		t.Fatalf("update deployment: %v", err)
	}
	job := createJobsTestJob(t, gdb, deployment.ID, db.JobQueued)
	exec := &dockerexec.MockExecutor{}
	svc := Service{DB: gdb, Cfg: jobsTestConfig(), Docker: exec, Events: events.NewBroker()}

	if err := svc.Launch(context.Background(), job.ID); err == nil {
		t.Fatal("expected missing admin key to be rejected")
	}
	if len(exec.Started) != 0 {
		t.Fatalf("expected runner not to start, got %d starts", len(exec.Started))
	}
}

func TestExpireTimedOutMarksJobExpiredAndStopsContainer(t *testing.T) {
	gdb := openJobsTestDB(t)
	project := createJobsTestProject(t, gdb)
	deployment := createJobsTestDeployment(t, gdb, project.ID)
	now := time.Now().UTC()
	startedAt := now.Add(-2 * time.Minute)
	job := createJobsTestJob(t, gdb, deployment.ID, db.JobExporting)
	containerID := "container-timeout"
	if err := gdb.Model(&job).Updates(map[string]any{
		"started_at":          startedAt,
		"docker_container_id": containerID,
	}).Error; err != nil {
		t.Fatalf("mark job started: %v", err)
	}
	token, err := CreateRunnerToken(gdb, job.ID, time.Hour)
	if err != nil {
		t.Fatalf("create runner token: %v", err)
	}
	exec := &recordingExecutor{}
	cfg := jobsTestConfig()
	cfg.BackupJobTimeout = time.Minute
	svc := Service{DB: gdb, Cfg: cfg, Docker: exec, Events: events.NewBroker()}

	expired, err := svc.ExpireTimedOut(context.Background(), now)
	if err != nil {
		t.Fatalf("expire timed out: %v", err)
	}
	if expired != 1 {
		t.Fatalf("expected one expired job, got %d", expired)
	}

	var stored db.BackupJob
	if err := gdb.First(&stored, "id = ?", job.ID).Error; err != nil {
		t.Fatalf("load stored job: %v", err)
	}
	if stored.Status != db.JobExpired {
		t.Fatalf("expected expired status, got %q", stored.Status)
	}
	if stored.FinishedAt == nil {
		t.Fatal("expected FinishedAt to be set")
	}
	if stored.ErrorMessage == nil || !strings.Contains(*stored.ErrorMessage, "timed out") {
		t.Fatalf("expected timeout error message, got %#v", stored.ErrorMessage)
	}
	if _, err := ValidateRunnerToken(gdb, job.ID, token); err == nil {
		t.Fatal("expected runner token to be revoked")
	}
	if len(exec.stopped) != 1 || exec.stopped[0] != containerID {
		t.Fatalf("expected container stop for %q, got %#v", containerID, exec.stopped)
	}
	if len(exec.removed) != 1 || exec.removed[0] != containerID {
		t.Fatalf("expected container remove for %q, got %#v", containerID, exec.removed)
	}
}

type progressDuringStartExecutor struct {
	onStart func()
}

func (e progressDuringStartExecutor) StartRunner(context.Context, dockerexec.StartRunnerRequest) (*dockerexec.StartRunnerResult, error) {
	e.onStart()
	return &dockerexec.StartRunnerResult{ContainerID: "container-race"}, nil
}

func (e progressDuringStartExecutor) StopContainer(context.Context, string, time.Duration) error {
	return nil
}

func (e progressDuringStartExecutor) RemoveContainer(context.Context, string) error {
	return nil
}

func (e progressDuringStartExecutor) InspectContainer(context.Context, string) (*dockerexec.ContainerState, error) {
	return nil, errors.New("not implemented")
}

type recordingExecutor struct {
	stopped []string
	removed []string
}

func (e *recordingExecutor) StartRunner(context.Context, dockerexec.StartRunnerRequest) (*dockerexec.StartRunnerResult, error) {
	return &dockerexec.StartRunnerResult{ContainerID: "recording"}, nil
}

func (e *recordingExecutor) StopContainer(_ context.Context, containerID string, _ time.Duration) error {
	e.stopped = append(e.stopped, containerID)
	return nil
}

func (e *recordingExecutor) RemoveContainer(_ context.Context, containerID string) error {
	e.removed = append(e.removed, containerID)
	return nil
}

func (e *recordingExecutor) InspectContainer(context.Context, string) (*dockerexec.ContainerState, error) {
	return nil, errors.New("not implemented")
}

func openJobsTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := db.Open(filepath.Join(t.TempDir(), "backupforge.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return gdb
}

func jobsTestConfig() config.Config {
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
	}
}

func createJobsTestProject(t *testing.T, gdb *gorm.DB) db.Project {
	t.Helper()
	now := time.Now().UTC()
	project := db.Project{ID: uuid.NewString(), Name: "Project", CreatedAt: now, UpdatedAt: now}
	if err := gdb.Create(&project).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func createJobsTestDeployment(t *testing.T, gdb *gorm.DB, projectID string) db.Deployment {
	t.Helper()
	now := time.Now().UTC()
	deployment := db.Deployment{ID: uuid.NewString(), ProjectID: projectID, Name: "Deployment", Kind: "convex_cloud", CreatedAt: now, UpdatedAt: now}
	if err := gdb.Create(&deployment).Error; err != nil {
		t.Fatalf("create deployment: %v", err)
	}
	return deployment
}

func createJobsTestJob(t *testing.T, gdb *gorm.DB, deploymentID, status string) db.BackupJob {
	t.Helper()
	now := time.Now().UTC()
	job := db.BackupJob{ID: uuid.NewString(), DeploymentID: deploymentID, Source: "manual", Status: status, Attempt: 1, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
	if err := gdb.Create(&job).Error; err != nil {
		t.Fatalf("create job: %v", err)
	}
	return job
}
