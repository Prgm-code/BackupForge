package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"backup-forge-orchestrator/internal/api"
	"backup-forge-orchestrator/internal/auth"
	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/dockerexec"
	"backup-forge-orchestrator/internal/events"
	"backup-forge-orchestrator/internal/jobs"
	"backup-forge-orchestrator/internal/scheduler"
	"backup-forge-orchestrator/internal/secrets"
	"backup-forge-orchestrator/internal/storage"
)

func main() {
	cfg := config.Load()
	gdb, err := db.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatal(err)
	}
	broker := events.NewBroker()
	sec := secrets.Service{DB: gdb, Key: cfg.SecretsEncryptionKey}
	dockerExec, err := dockerexec.NewDockerExecutor()
	exec, err := selectDockerExecutor(cfg, dockerExec, err)
	if err != nil {
		log.Fatal(err)
	}
	st, err := storage.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	jobSvc := jobs.Service{DB: gdb, Cfg: cfg, Docker: exec, Events: broker, Secrets: sec}
	srv := &api.Server{
		DB: gdb, Cfg: cfg,
		Auth:    auth.Service{DB: gdb, Cfg: cfg},
		Secrets: sec,
		Jobs:    jobSvc,
		Events:  broker,
		Storage: st,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go jobSvc.RunTimeoutReaper(ctx, cfg.SchedulerTick)
	go scheduler.Scheduler{DB: gdb, Cfg: cfg, Jobs: jobSvc, Events: broker}.Run(ctx)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.NewRouter(srv),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()
	log.Printf("backup-server listening on %s", cfg.HTTPAddr)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func selectDockerExecutor(cfg config.Config, dockerExec dockerexec.Executor, dockerErr error) (dockerexec.Executor, error) {
	if cfg.AppEnv == "production" && cfg.AllowMockDocker {
		return nil, fmt.Errorf("ALLOW_MOCK_DOCKER cannot be true when APP_ENV=production")
	}
	if dockerErr == nil && dockerExec != nil {
		return dockerExec, nil
	}
	if cfg.AllowMockDocker {
		log.Printf("WARNING: Docker unavailable at startup (%v); using mock docker executor because ALLOW_MOCK_DOCKER=true", dockerErr)
		return &dockerexec.MockExecutor{}, nil
	}
	if dockerErr == nil {
		dockerErr = fmt.Errorf("docker executor was not initialized")
	}
	return nil, fmt.Errorf("docker unavailable at startup: %w; set ALLOW_MOCK_DOCKER=true only for development without real backups", dockerErr)
}
