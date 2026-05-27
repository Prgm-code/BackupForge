package netpolicy

import (
	"testing"

	"backup-forge-orchestrator/internal/config"
)

func TestValidateConvexURLAllowsPublicHTTPSHostsByDefault(t *testing.T) {
	cfg := config.Config{}

	got, err := ValidateConvexURL("https://convex.example.com:3210", cfg)
	if err != nil {
		t.Fatalf("validate allowed URL: %v", err)
	}
	if got != "https://convex.example.com:3210" {
		t.Fatalf("expected normalized URL, got %q", got)
	}

	if _, err := ValidateConvexURL("http://convex.example.com", cfg); err == nil {
		t.Fatal("expected http URL to be rejected")
	}
}

func TestValidateConvexURLBlocksPrivateTargetsUnlessOverridden(t *testing.T) {
	cfg := config.Config{}

	for _, raw := range []string{
		"https://127.0.0.1:3210",
		"https://convex:3210",
		"https://host.docker.internal:3210",
	} {
		if _, err := ValidateConvexURL(raw, cfg); err == nil {
			t.Fatalf("expected private target %q to be rejected", raw)
		}
	}

	cfg.AllowPrivateConvexURLs = true
	if _, err := ValidateConvexURL("https://convex:3210", cfg); err != nil {
		t.Fatalf("expected private target override to allow URL: %v", err)
	}
}
