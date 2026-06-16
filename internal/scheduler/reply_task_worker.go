package scheduler

import (
	"context"
	"log/slog"
	"time"

	"channel-gateway/internal/replies"

	"github.com/google/uuid"
)

type ReplyTaskWorker struct {
	logger   *slog.Logger
	repo     *replies.Repository
	outbox   replyCommentOutbox
	autoSend bool
	interval time.Duration
}

type replyCommentOutbox interface {
	CreateReplyCommentJob(ctx context.Context, replyTaskID uuid.UUID) error
}

func NewReplyTaskWorker(logger *slog.Logger, repo *replies.Repository, outbox replyCommentOutbox, autoSend bool, interval time.Duration) *ReplyTaskWorker {
	return &ReplyTaskWorker{logger: logger, repo: repo, outbox: outbox, autoSend: autoSend, interval: interval}
}

func (w *ReplyTaskWorker) Run(ctx context.Context) error {
	if w.interval <= 0 {
		w.interval = 10 * time.Second
	}
	w.logger.Info("reply task worker started", "interval", w.interval.String(), "auto_send", w.autoSend)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.runOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("reply task worker stopped")
			return nil
		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *ReplyTaskWorker) runOnce(ctx context.Context) {
	defer func() {
		if recovered := recover(); recovered != nil {
			w.logger.Error("reply task worker recovered panic", "error", recovered)
		}
	}()
	if !w.autoSend {
		return
	}
	tasks, err := w.repo.ListPendingAutoSend(ctx, 50)
	if err != nil {
		w.logger.Error("list pending reply tasks failed", "error", err)
		return
	}
	for _, task := range tasks {
		if err := w.repo.ApproveTask(ctx, task.ID); err != nil {
			w.logger.Error("approve reply task failed", "task_id", task.ID.String(), "error", err)
			continue
		}
		if w.outbox == nil {
			continue
		}
		if err := w.outbox.CreateReplyCommentJob(ctx, task.ID); err != nil {
			w.logger.Error("create reply comment outbox failed", "task_id", task.ID.String(), "error", err)
		}
	}
}
