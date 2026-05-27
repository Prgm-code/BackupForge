package main

import (
	"context"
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
	if err != nil {
		log.Printf("docker unavailable at startup: %v", err)
		dockerExec = nil
	}
	if dockerExec == nil {
		log.Print("using mock docker executor")
	}
	var exec dockerexec.Executor
	if dockerExec != nil {
		exec = dockerExec
	} else {
		exec = &dockerexec.MockExecutor{}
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
