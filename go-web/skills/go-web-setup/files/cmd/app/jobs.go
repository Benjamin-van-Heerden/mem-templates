package main

import (
	"context"
	"log/slog"
	"time"
)

// every runs job at once and then every interval until ctx ends. A failure is logged and retried at the next tick.
func every(ctx context.Context, interval time.Duration, name string, log *slog.Logger, job func(context.Context) (int64, error)) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if n, err := job(ctx); err != nil && ctx.Err() == nil {
			log.Error("job failed", "job", name, "err", err)
		} else if n > 0 {
			log.Info("job done", "job", name, "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
