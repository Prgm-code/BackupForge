package runner

import (
	"testing"
	"time"
)

func TestBackupManifestIncludesProjectAndDeploymentNames(t *testing.T) {
	createdAt := time.Date(2026, 5, 27, 12, 0, 0, 0, time.UTC)
	manifest := backupManifest(
		Config{JobID: "job-1", ProjectName: "Billing", DeploymentName: "Production"},
		"backup.zip",
		"abc123",
		42,
		createdAt,
	)

	if manifest["project_name"] != "Billing" {
		t.Fatalf("expected project_name in manifest, got %#v", manifest["project_name"])
	}
	if manifest["deployment_name"] != "Production" {
		t.Fatalf("expected deployment_name in manifest, got %#v", manifest["deployment_name"])
	}
	if manifest["created_at"] != createdAt {
		t.Fatalf("expected created_at to be preserved, got %#v", manifest["created_at"])
	}
}

func TestLoadConfigParsesBackupJobTimeout(t *testing.T) {
	t.Setenv("BACKUP_JOB_TIMEOUT_SECONDS", "120")

	cfg := LoadConfig()

	if cfg.JobTimeout != 2*time.Minute {
		t.Fatalf("expected timeout %s, got %s", 2*time.Minute, cfg.JobTimeout)
	}
}
