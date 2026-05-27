package jobs

import (
	"testing"

	"backup-forge-orchestrator/internal/db"
)

func TestTransitions(t *testing.T) {
	if !CanTransition(db.JobQueued, db.JobClaimed) {
		t.Fatal("queued should transition to claimed")
	}
	if CanTransition(db.JobCompleted, db.JobFailed) {
		t.Fatal("completed must be terminal")
	}
	if !IsTerminal(db.JobFailed) {
		t.Fatal("failed must be terminal")
	}
}

func TestRunnerReachableEndpointLeavesEndpointWhenHostGatewayDisabled(t *testing.T) {
	if got := runnerReachableEndpoint("http://localhost:9000", false); got != "http://localhost:9000" {
		t.Fatalf("runnerReachableEndpoint disabled = %q", got)
	}
}

func TestRunnerReachableEndpointUsesHostGatewayWhenEnabled(t *testing.T) {
	cases := map[string]string{
		"http://localhost:9000":     "http://host.docker.internal:9000",
		"http://127.0.0.1:9000":     "http://host.docker.internal:9000",
		"http://[::1]:9000":         "http://host.docker.internal:9000",
		"http://minio:9000":         "http://minio:9000",
		"https://storage.test:9443": "https://storage.test:9443",
	}
	for input, want := range cases {
		if got := runnerReachableEndpoint(input, true); got != want {
			t.Fatalf("runnerReachableEndpoint(%q) = %q, want %q", input, got, want)
		}
	}
}
