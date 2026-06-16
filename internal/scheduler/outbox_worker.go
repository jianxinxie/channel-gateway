package scheduler

import (
	"context"
	"log/slog"
	"time"

	"channel-gateway/internal/outbox"
)

type OutboxWorker struct {
	logger   *slog.Logger
	service  *outbox.Service
	interval time.Duration
}

func NewOutboxWorker(logger *slog.Logger, service *outbox.Service, interval time.Duration) *OutboxWorker {
	return &OutboxWorker{logger: logger, service: service, interval: interval}
}

func (w *OutboxWorker) Run(ctx context.Context) error {
	if w.interval <= 0 {
		w.interval = 10 * time.Second
	}
	w.logger.Info("outbox worker started", "interval", w.interval.String())
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.runOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("outbox worker stopped")
			return nil
		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *OutboxWorker) runOnce(ctx context.Context) {
	defer func() {
		if recovered := recover(); recovered != nil {
			w.logger.Error("outbox worker recovered panic", "error", recovered)
		}
	}()
	if err := w.service.ProcessDue(ctx, 50); err != nil {
		w.logger.Error("process outbox jobs failed", "error", err)
	}
}
