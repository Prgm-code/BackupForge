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
	if err := runner.Run(ctx, runner.LoadConfig()); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
