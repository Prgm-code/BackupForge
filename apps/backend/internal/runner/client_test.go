package runner

import "testing"

func TestSanitize(t *testing.T) {
	cfg := Config{ConvexAdminKey: "admin-secret", S3SecretKey: "s3-secret", RunnerToken: "runner-token"}
	got := sanitize("admin-secret s3-secret runner-token visible", cfg)
	if got != "[REDACTED] [REDACTED] [REDACTED] visible" {
		t.Fatalf("unexpected sanitized output: %q", got)
	}
}
