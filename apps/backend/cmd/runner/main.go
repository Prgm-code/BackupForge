package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"backup-forge-orchestrator/internal/runner"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cfg := runner.LoadConfig()
	if cfg.JobTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.JobTimeout)
		defer cancel()
	}
	if err := runner.Run(ctx, cfg); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Printf("backup timed out after %s: %v", cfg.JobTimeout, err)
		} else {
			log.Print(err)
		}
		os.Exit(1)
	}
}
