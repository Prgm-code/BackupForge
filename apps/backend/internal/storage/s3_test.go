package storage

import (
	"testing"
	"time"
)

func TestBuildPrefix(t *testing.T) {
	got := BuildPrefix("root", "project1", "dep1", "job1", time.Date(2026, 5, 26, 1, 2, 3, 0, time.UTC))
	want := "root/projects/project1/deployments/dep1/2026/05/26/job1"
	if got != want {
		t.Fatalf("prefix mismatch: got %q want %q", got, want)
	}
}
