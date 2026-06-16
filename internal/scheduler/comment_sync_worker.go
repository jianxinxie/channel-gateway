package scheduler

import (
	"context"
	"log/slog"
	"time"

	"channel-gateway/internal/comments"
	"channel-gateway/internal/posts"
)

type CommentSyncWorker struct {
	logger         *slog.Logger
	postService    *posts.Service
	commentService *comments.Service
	interval       time.Duration
}

func NewCommentSyncWorker(logger *slog.Logger, postService *posts.Service, commentService *comments.Service, interval time.Duration) *CommentSyncWorker {
	return &CommentSyncWorker{
		logger:         logger,
		postService:    postService,
		commentService: commentService,
		interval:       interval,
	}
}

func (w *CommentSyncWorker) Run(ctx context.Context) error {
	if w.interval <= 0 {
		w.interval = time.Minute
	}
	w.logger.Info("comment sync worker started", "interval", w.interval.String())
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.runOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("comment sync worker stopped")
			return nil
		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *CommentSyncWorker) runOnce(ctx context.Context) {
	defer func() {
		if recovered := recover(); recovered != nil {
			w.logger.Error("comment sync worker recovered panic", "error", recovered)
		}
	}()
	if err := w.postService.SyncAllActiveAccounts(ctx); err != nil {
		w.logger.Error("sync posts failed", "error", err)
	}
	if err := w.commentService.SyncAllActiveAccounts(ctx); err != nil {
		w.logger.Error("sync comments failed", "error", err)
	}
}
