package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/app"
)

type applicationRunner interface {
	Run(ctx context.Context) error
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, func() (applicationRunner, error) {
		return app.New()
	}); err != nil {
		log.Fatalf("%v", err)
	}
}

func run(ctx context.Context, build func() (applicationRunner, error)) error {
	application, err := build()
	if err != nil {
		return fmt.Errorf("failed to build application: %w", err)
	}

	if err := application.Run(ctx); err != nil {
		return fmt.Errorf("application stopped with error: %w", err)
	}

	return nil
}
