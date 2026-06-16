package scheduler

import (
	"context"
	"log/slog"
	"time"

	"channel-gateway/internal/direct_messages"
)

type DirectMessageWorker struct {
	logger   *slog.Logger
	service  *direct_messages.Service
	interval time.Duration
}

func NewDirectMessageWorker(logger *slog.Logger, service *direct_messages.Service, interval time.Duration) *DirectMessageWorker {
	return &DirectMessageWorker{logger: logger, service: service, interval: interval}
}

func (w *DirectMessageWorker) Run(ctx context.Context) error {
	if w.interval <= 0 {
		w.interval = 5 * time.Second
	}
	w.logger.Info("direct message worker started", "interval", w.interval.String())
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.runOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("direct message worker stopped")
			return nil
		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *DirectMessageWorker) runOnce(ctx context.Context) {
	defer func() {
		if recovered := recover(); recovered != nil {
			w.logger.Error("direct message worker recovered panic", "error", recovered)
		}
	}()
	if err := w.service.ProcessPendingReplyTasks(ctx, 50); err != nil {
		w.logger.Error("process pending direct message reply tasks failed", "error", err)
	}
}
