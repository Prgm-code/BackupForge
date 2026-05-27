package scheduler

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
	"backup-forge-orchestrator/internal/jobs"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestTickCreatesScheduledJobAndUpdatesPolicy(t *testing.T) {
	gdb := openTestDB(t)
	project := createTestProject(t, gdb)
	deployment := createTestDeployment(t, gdb, project.ID)
	policy := createDuePolicy(t, gdb, deployment.ID)
	mockDocker := &dockerexec.MockExecutor{}
	jobSvc := jobs.Service{DB: gdb, Cfg: testConfig(), Docker: mockDocker, Events: events.NewBroker()}

	err := Scheduler{DB: gdb, Cfg: testConfig(), Jobs: jobSvc, Events: events.NewBroker()}.Tick(context.Background())
	if err != nil {
		t.Fatalf("tick failed: %v", err)
	}

	var storedPolicy db.BackupPolicy
	if err := gdb.First(&storedPolicy, "id = ?", policy.ID).Error; err != nil {
		t.Fatalf("load policy: %v", err)
	}
	if storedPolicy.LastRunAt == nil {
		t.Fatal("expected LastRunAt to be set")
	}
	if !storedPolicy.NextRunAt.After(policy.NextRunAt) {
		t.Fatalf("expected next run to advance, got %s <= %s", storedPolicy.NextRunAt, policy.NextRunAt)
	}

	var job db.BackupJob
	if err := gdb.First(&job, "policy_id = ?", policy.ID).Error; err != nil {
		t.Fatalf("load scheduled job: %v", err)
	}
	if job.Source != "scheduled" {
		t.Fatalf("expected scheduled source, got %q", job.Source)
	}
	if job.Status != db.JobPreparing {
		t.Fatalf("expected preparing after mock launch, got %q", job.Status)
	}
	if len(mockDocker.Started) != 1 {
		t.Fatalf("expected one runner start, got %d", len(mockDocker.Started))
	}
}

func TestTickMarksScheduledJobFailedWhenLaunchFails(t *testing.T) {
	gdb := openTestDB(t)
	project := createTestProject(t, gdb)
	deployment := createTestDeployment(t, gdb, project.ID)
	policy := createDuePolicy(t, gdb, deployment.ID)
	jobSvc := jobs.Service{DB: gdb, Cfg: testConfig(), Docker: failingExecutor{}, Events: events.NewBroker()}

	err := Scheduler{DB: gdb, Cfg: testConfig(), Jobs: jobSvc, Events: events.NewBroker()}.Tick(context.Background())
	if err != nil {
		t.Fatalf("tick failed: %v", err)
	}

	var job db.BackupJob
	if err := gdb.First(&job, "policy_id = ?", policy.ID).Error; err != nil {
		t.Fatalf("load scheduled job: %v", err)
	}
	if job.Status != db.JobFailed {
		t.Fatalf("expected failed job, got %q", job.Status)
	}
	if job.ErrorMessage == nil || *job.ErrorMessage == "" {
		t.Fatal("expected launch error message")
	}
	if job.FinishedAt == nil {
		t.Fatal("expected failed job to have FinishedAt")
	}
}

type failingExecutor struct{}

func (f failingExecutor) StartRunner(context.Context, dockerexec.StartRunnerRequest) (*dockerexec.StartRunnerResult, error) {
	return nil, errors.New("docker unavailable")
}

func (f failingExecutor) StopContainer(context.Context, string, time.Duration) error {
	return nil
}

func (f failingExecutor) RemoveContainer(context.Context, string) error {
	return nil
}

func (f failingExecutor) InspectContainer(context.Context, string) (*dockerexec.ContainerState, error) {
	return nil, errors.New("docker unavailable")
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := db.Open(filepath.Join(t.TempDir(), "backupforge.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return gdb
}

func testConfig() config.Config {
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

func createTestProject(t *testing.T, gdb *gorm.DB) db.Project {
	t.Helper()
	now := time.Now().UTC()
	project := db.Project{ID: uuid.NewString(), Name: "Project", CreatedAt: now, UpdatedAt: now}
	if err := gdb.Create(&project).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func createTestDeployment(t *testing.T, gdb *gorm.DB, projectID string) db.Deployment {
	t.Helper()
	now := time.Now().UTC()
	deployment := db.Deployment{ID: uuid.NewString(), ProjectID: projectID, Name: "Deployment", Kind: "convex_cloud", CreatedAt: now, UpdatedAt: now}
	if err := gdb.Create(&deployment).Error; err != nil {
		t.Fatalf("create deployment: %v", err)
	}
	return deployment
}

func createDuePolicy(t *testing.T, gdb *gorm.DB, deploymentID string) db.BackupPolicy {
	t.Helper()
	now := time.Now().UTC()
	policy := db.BackupPolicy{
		ID:             uuid.NewString(),
		DeploymentID:   deploymentID,
		Enabled:        true,
		CronExpr:       "* * * * *",
		Timezone:       "UTC",
		RetentionCount: 7,
		MaxConcurrent:  1,
		NextRunAt:      now.Add(-time.Minute),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := gdb.Create(&policy).Error; err != nil {
		t.Fatalf("create policy: %v", err)
	}
	return policy
}
