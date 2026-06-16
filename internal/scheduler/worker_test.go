package scheduler

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/adapters/douyin"
	"channel-gateway/internal/comments"
	"channel-gateway/internal/direct_messages"
	"channel-gateway/internal/leads"
	"channel-gateway/internal/outbox"
	tokencrypto "channel-gateway/internal/pkg/crypto"
	"channel-gateway/internal/posts"
	"channel-gateway/internal/replies"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestWorkersStopOnContextCancel(t *testing.T) {
	deps := newSchedulerTestDeps(t)
	workers := map[string]func(context.Context) error{
		"comment_sync": func(ctx context.Context) error {
			return NewCommentSyncWorker(deps.logger, deps.postService, deps.commentService, time.Hour).Run(ctx)
		},
		"reply_task": func(ctx context.Context) error {
			return NewReplyTaskWorker(deps.logger, deps.replyRepo, deps.outboxService, true, time.Hour).Run(ctx)
		},
		"direct_message": func(ctx context.Context) error {
			return NewDirectMessageWorker(deps.logger, deps.directMessageService, time.Hour).Run(ctx)
		},
		"outbox": func(ctx context.Context) error {
			return NewOutboxWorker(deps.logger, deps.outboxService, time.Hour).Run(ctx)
		},
		"token_refresh": func(ctx context.Context) error {
			return NewTokenRefreshWorker(deps.logger, deps.accountService, time.Hour).Run(ctx)
		},
	}

	for name, run := range workers {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() {
				done <- run(ctx)
			}()
			cancel()
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("worker returned error: %v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("worker did not stop after context cancellation")
			}
		})
	}
}

type schedulerTestDeps struct {
	logger               *slog.Logger
	accountService       *accounts.Service
	postService          *posts.Service
	commentService       *comments.Service
	directMessageService *direct_messages.Service
	outboxService        *outbox.Service
	replyRepo            *replies.Repository
}

func newSchedulerTestDeps(t *testing.T) schedulerTestDeps {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&accounts.SocialAccount{},
		&posts.SocialPost{},
		&comments.SocialComment{},
		&replies.ReplyRule{},
		&replies.ReplyTask{},
		&leads.LeadRecord{},
		&direct_messages.PrivateMessageSession{},
		&direct_messages.PrivateMessage{},
		&direct_messages.DirectMessageReplyTask{},
		&outbox.Job{},
	); err != nil {
		t.Fatal(err)
	}
	crypto, err := tokencrypto.NewTokenCrypto("test-key")
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	providers := adapters.NewRegistry(douyin.NewMockProvider())
	accountRepo := accounts.NewRepository(db)
	postRepo := posts.NewRepository(db)
	commentRepo := comments.NewRepository(db)
	replyRepo := replies.NewRepository(db)
	leadRepo := leads.NewRepository(db)
	dmRepo := direct_messages.NewRepository(db)
	accountService := accounts.NewService(accountRepo, providers, crypto)
	postService := posts.NewService(accountRepo, postRepo, providers, crypto)
	replyService := replies.NewService(replyRepo)
	leadService := leads.NewService(leadRepo)
	commentService := comments.NewService(accountRepo, postRepo, commentRepo, replyService, leadService, providers, crypto)
	outboxService := outbox.NewService(outbox.NewRepository(db), accountRepo, commentRepo, postRepo, replyRepo, leadRepo, dmRepo, providers, crypto)
	directMessageService := direct_messages.NewService(
		dmRepo,
		accountRepo,
		commentRepo,
		postRepo,
		leadRepo,
		providers,
		direct_messages.NewRuleBasedFallbackGenerator(),
		direct_messages.NewRuleBasedFallbackGenerator(),
		outboxService,
		logger,
	)
	return schedulerTestDeps{
		logger:               logger,
		accountService:       accountService,
		postService:          postService,
		commentService:       commentService,
		directMessageService: directMessageService,
		outboxService:        outboxService,
		replyRepo:            replyRepo,
	}
}
