package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitize(t *testing.T) {
	cfg := Config{ConvexAdminKey: "admin-secret", S3SecretKey: "s3-secret", RunnerToken: "runner-token"}
	got := sanitize("admin-secret s3-secret runner-token visible", cfg)
	if got != "[REDACTED] [REDACTED] [REDACTED] visible" {
		t.Fatalf("unexpected sanitized output: %q", got)
	}
}

func TestPrepareConvexWorkspaceWritesPackageJSON(t *testing.T) {
	dir := t.TempDir()
	if err := prepareConvexWorkspace(dir); err != nil {
		t.Fatalf("prepare workspace: %v", err)
	}
	payload, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		t.Fatalf("read package.json: %v", err)
	}
	if !strings.Contains(string(payload), `"convex"`) {
		t.Fatalf("package.json does not declare convex dependency: %s", payload)
	}
}

func TestExportedBackupArtifactUsesConvexZipName(t *testing.T) {
	dir := t.TempDir()
	backupPath := filepath.Join(dir, "snapshot-prod-2026-05-27.zip")
	if err := os.WriteFile(backupPath, []byte("zip"), 0o644); err != nil {
		t.Fatalf("write backup: %v", err)
	}
	path, name, err := exportedBackupArtifact(dir)
	if err != nil {
		t.Fatalf("exportedBackupArtifact: %v", err)
	}
	if path != backupPath {
		t.Fatalf("path = %q, want %q", path, backupPath)
	}
	if name != "snapshot-prod-2026-05-27.zip" {
		t.Fatalf("name = %q", name)
	}
}
