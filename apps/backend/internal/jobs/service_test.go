package jobs

import (
	"context"
	"errors"
	"path/filepath"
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
