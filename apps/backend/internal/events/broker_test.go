package events

import (
	"encoding/json"
	"testing"
	"time"

	"backup-forge-orchestrator/internal/db"
)

func TestEventDataForRoleFiltersNotificationForViewer(t *testing.T) {
	notification := db.NotificationEvent{
		ID:        "notification-1",
		Type:      "backup_failed",
		Status:    "pending",
		Recipient: "admin",
		Subject:   "Backup failed",
		Body:      "convex export failed with internal details",
		CreatedAt: time.Now().UTC(),
	}

	if _, ok := eventDataForRole("notification.created", notification, db.RoleViewer); ok {
		t.Fatal("expected viewer notification event to be filtered")
	}

	data, ok := eventDataForRole("notification.created", notification, db.RoleAdmin)
	if !ok {
		t.Fatal("expected admin notification event")
	}
	payload := marshalMap(t, data)
	if _, ok := payload["Body"]; ok {
		t.Fatalf("notification event exposed body: %#v", payload)
	}
	if payload["Subject"] != notification.Subject {
		t.Fatalf("expected subject in notification DTO, got %#v", payload)
	}
}

func TestEventDataForRoleRedactsBackupJobForViewer(t *testing.T) {
	message := "runner failed with private details"
	containerID := "abc123"
	job := db.BackupJob{
		ID:                "job-1",
		DeploymentID:      "deployment-1",
		Status:            db.JobFailed,
		Source:            "manual",
		Attempt:           1,
		MaxAttempts:       3,
		DockerContainerID: &containerID,
		ErrorMessage:      &message,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}

	data, ok := eventDataForRole("backup_job.failed", job, db.RoleViewer)
	if !ok {
		t.Fatal("expected viewer job event")
	}
	payload := marshalMap(t, data)
	for _, key := range []string{"ErrorMessage", "DockerContainerID", "Deployment"} {
		if _, ok := payload[key]; ok {
			t.Fatalf("viewer job event exposed %s: %#v", key, payload)
		}
	}
	if payload["ID"] != job.ID || payload["DeploymentID"] != job.DeploymentID {
		t.Fatalf("expected job identifiers in DTO, got %#v", payload)
	}
}

func TestEventDataForRoleRedactsArtifactStorageLocation(t *testing.T) {
	endpoint := "http://minio:9000"
	artifact := db.BackupArtifact{
		ID:           "artifact-1",
		JobID:        "job-1",
		ArtifactType: db.ArtifactBackupZip,
		Provider:     "s3",
		Endpoint:     &endpoint,
		Bucket:       "backups",
		ObjectKey:    "private/job-1/backup.zip",
		SizeBytes:    123,
		SHA256:       "abc",
		ContentType:  "application/zip",
		CreatedAt:    time.Now().UTC(),
	}

	data, ok := eventDataForRole("artifact.created", artifact, db.RoleViewer)
	if !ok {
		t.Fatal("expected artifact event")
	}
	payload := marshalMap(t, data)
	for _, key := range []string{"Endpoint", "Bucket", "ObjectKey"} {
		if _, ok := payload[key]; ok {
			t.Fatalf("artifact event exposed %s: %#v", key, payload)
		}
	}
	if payload["ArtifactType"] != artifact.ArtifactType {
		t.Fatalf("expected artifact type in DTO, got %#v", payload)
	}
}

func marshalMap(t *testing.T, data any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal event DTO: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal event DTO: %v", err)
	}
	return payload
}
