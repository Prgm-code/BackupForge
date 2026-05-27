package storage

import (
	"context"
	"net/url"
	"testing"
	"time"

	"backup-forge-orchestrator/internal/config"
)

func TestBuildPrefix(t *testing.T) {
	got := BuildPrefix("root", "project1", "dep1", "job1", time.Date(2026, 5, 26, 1, 2, 3, 0, time.UTC))
	want := "root/projects/project1/deployments/dep1/2026/05/26/job1"
	if got != want {
		t.Fatalf("prefix mismatch: got %q want %q", got, want)
	}
}

func TestPresignedGetUsesPublicEndpointWhenConfigured(t *testing.T) {
	client, err := New(config.Config{
		S3Endpoint:        "http://minio:9000",
		S3PublicEndpoint:  "http://localhost:9000",
		S3Region:          "us-east-1",
		S3Bucket:          "convex-backups",
		S3AccessKeyID:     "minioadmin",
		S3SecretAccessKey: "minioadmin",
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	signedURL, _, err := client.PresignedGet(context.Background(), "projects/job/backup.zip", time.Minute)
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	parsed, err := url.Parse(signedURL)
	if err != nil {
		t.Fatalf("parse signed url: %v", err)
	}
	if parsed.Host != "localhost:9000" {
		t.Fatalf("expected public host localhost:9000, got %q in %s", parsed.Host, signedURL)
	}
}
