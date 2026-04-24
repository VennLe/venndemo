package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"time"
)

func main() {
	finished := make(chan struct{})
	ctx, stop := signal.NotifyContext(context.Background(), os.Kill, os.Interrupt)
	defer stop()
	slog.Info("running")

	go func() {
		time.Sleep(time.Second * 2)
		finished <- struct{}{}
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutting down")
	case <-finished:
		slog.Info("finished")
	}
}
