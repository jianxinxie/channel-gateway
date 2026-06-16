package scheduler

import (
	"context"
	"log/slog"
	"time"

	"channel-gateway/internal/accounts"
)

type TokenRefreshWorker struct {
	logger   *slog.Logger
	service  *accounts.Service
	interval time.Duration
}

func NewTokenRefreshWorker(logger *slog.Logger, service *accounts.Service, interval time.Duration) *TokenRefreshWorker {
	return &TokenRefreshWorker{logger: logger, service: service, interval: interval}
}

func (w *TokenRefreshWorker) Run(ctx context.Context) error {
	if w.interval <= 0 {
		w.interval = 5 * time.Minute
	}
	w.logger.Info("token refresh worker started", "interval", w.interval.String())
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.runOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("token refresh worker stopped")
			return nil
		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *TokenRefreshWorker) runOnce(ctx context.Context) {
	defer func() {
		if recovered := recover(); recovered != nil {
			w.logger.Error("token refresh worker recovered panic", "error", recovered)
		}
	}()
	result, err := w.service.RefreshExpiringTokens(ctx, 30*time.Minute)
	if err != nil {
		w.logger.Error("refresh expiring tokens failed", "error", err)
		return
	}
	if result.Scanned > 0 {
		w.logger.Info("token refresh completed", "scanned", result.Scanned, "refreshed", result.Refreshed, "failed", result.Failed)
	}
}
