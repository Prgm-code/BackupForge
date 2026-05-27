package main

import (
	"errors"
	"testing"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/dockerexec"
)

func TestSelectDockerExecutorRequiresExplicitMockFlag(t *testing.T) {
	_, err := selectDockerExecutor(config.Config{AppEnv: "development"}, nil, errors.New("docker unavailable"))
	if err == nil {
		t.Fatal("expected docker startup error without ALLOW_MOCK_DOCKER")
	}
}

func TestSelectDockerExecutorAllowsMockOnlyWhenConfigured(t *testing.T) {
	exec, err := selectDockerExecutor(config.Config{AppEnv: "development", AllowMockDocker: true}, nil, errors.New("docker unavailable"))
	if err != nil {
		t.Fatalf("select docker executor: %v", err)
	}
	if _, ok := exec.(*dockerexec.MockExecutor); !ok {
		t.Fatalf("expected mock executor, got %T", exec)
	}
}

func TestSelectDockerExecutorRejectsMockInProduction(t *testing.T) {
	_, err := selectDockerExecutor(config.Config{AppEnv: "production", AllowMockDocker: true}, &dockerexec.MockExecutor{}, nil)
	if err == nil {
		t.Fatal("expected production mock executor to be rejected")
	}
}
