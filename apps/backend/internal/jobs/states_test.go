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
