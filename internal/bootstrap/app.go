package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/adapters/douyin"
	"channel-gateway/internal/adapters/xiaohongshu"
	"channel-gateway/internal/comments"
	"channel-gateway/internal/direct_messages"
	"channel-gateway/internal/leads"
	"channel-gateway/internal/middleware"
	"channel-gateway/internal/outbox"
	tokencrypto "channel-gateway/internal/pkg/crypto"
	"channel-gateway/internal/posts"
	"channel-gateway/internal/replies"
	"channel-gateway/internal/scheduler"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type App struct {
	Config *Config
	Logger *slog.Logger
	DB     *gorm.DB
	Redis  *redis.Client

	httpServer *http.Server

	commentSyncWorker   *scheduler.CommentSyncWorker
	replyTaskWorker     *scheduler.ReplyTaskWorker
	directMessageWorker *scheduler.DirectMessageWorker
	outboxWorker        *scheduler.OutboxWorker
	tokenRefreshWorker  *scheduler.TokenRefreshWorker
}

func NewApp(ctx context.Context) (*App, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	logger := NewLogger(cfg)

	if cfg.RunMode != "all" {
		logger.Warn("only RUN_MODE=all is implemented in v1", "run_mode", cfg.RunMode)
	}

	db, err := InitDB(ctx, cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("init db: %w", err)
	}
	redisClient, err := InitRedis(ctx, cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("init redis: %w", err)
	}

	tokenCrypto, err := tokencrypto.NewTokenCrypto(cfg.TokenEncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("init token crypto: %w", err)
	}

	providers := adapters.NewRegistry(
		douyin.NewMockProvider(),
		xiaohongshu.NewMockProvider(),
	)

	accountRepo := accounts.NewRepository(db)
	postRepo := posts.NewRepository(db)
	commentRepo := comments.NewRepository(db)
	replyRepo := replies.NewRepository(db)
	leadRepo := leads.NewRepository(db)
	directMessageRepo := direct_messages.NewRepository(db)
	outboxRepo := outbox.NewRepository(db)

	accountService := accounts.NewService(accountRepo, providers, tokenCrypto)
	postService := posts.NewService(accountRepo, postRepo, providers, tokenCrypto)
	replyService := replies.NewService(replyRepo)
	leadService := leads.NewService(leadRepo)
	commentService := comments.NewService(accountRepo, postRepo, commentRepo, replyService, leadService, providers, tokenCrypto)
	outboxService := outbox.NewService(outboxRepo, accountRepo, commentRepo, postRepo, replyRepo, leadRepo, directMessageRepo, providers, tokenCrypto)
	directMessageService := direct_messages.NewService(
		directMessageRepo,
		accountRepo,
		commentRepo,
		postRepo,
		leadRepo,
		providers,
		buildDirectMessageGenerator(cfg),
		direct_messages.NewRuleBasedFallbackGenerator(),
		outboxService,
		logger,
	)

	router := buildRouter(cfg, logger, accountService, postService, commentService, directMessageService, commentRepo, replyRepo, leadRepo, outboxService)

	return &App{
		Config: cfg,
		Logger: logger,
		DB:     db,
		Redis:  redisClient,
		httpServer: &http.Server{
			Addr:              ":" + cfg.AppPort,
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
		},
		commentSyncWorker:   scheduler.NewCommentSyncWorker(logger, postService, commentService, cfg.CommentSyncEvery),
		replyTaskWorker:     scheduler.NewReplyTaskWorker(logger, replyRepo, outboxService, cfg.AutoSendCommentReply, cfg.ReplyTaskEvery),
		directMessageWorker: scheduler.NewDirectMessageWorker(logger, directMessageService, cfg.DMWorkerEvery),
		outboxWorker:        scheduler.NewOutboxWorker(logger, outboxService, cfg.OutboxEvery),
		tokenRefreshWorker:  scheduler.NewTokenRefreshWorker(logger, accountService, cfg.TokenRefreshEvery),
	}, nil
}

func buildDirectMessageGenerator(cfg *Config) direct_messages.DirectMessageReplyGenerator {
	switch cfg.DMBotGenerator {
	case "openclaw":
		return direct_messages.NewOpenClawAgentReplyGenerator(direct_messages.OpenClawAgentConfig{
			Endpoint: cfg.OpenClawEndpoint,
			Token:    cfg.OpenClawToken,
			AgentID:  cfg.OpenClawAgentID,
			Timeout:  cfg.OpenClawTimeout,
		})
	case "fallback":
		return direct_messages.NewRuleBasedFallbackGenerator()
	default:
		return direct_messages.NewLLMReplyGenerator(direct_messages.LLMReplyGeneratorConfig{
			BaseURL: cfg.LLMBaseURL,
			APIKey:  cfg.LLMAPIKey,
			Model:   cfg.LLMModel,
			Timeout: cfg.LLMTimeout,
		})
	}
}

func buildRouter(
	cfg *Config,
	logger *slog.Logger,
	accountService *accounts.Service,
	postService *posts.Service,
	commentService *comments.Service,
	directMessageService *direct_messages.Service,
	commentRepo *comments.Repository,
	replyRepo *replies.Repository,
	leadRepo *leads.Repository,
	outboxService *outbox.Service,
) *gin.Engine {
	if cfg.AppEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(middleware.RequestID())
	router.Use(middleware.CORS())
	router.Use(middleware.Recovery(logger))

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	api.Use(middleware.NoopAuth())
	accounts.NewHandler(accountService, cfg.DouyinRedirectURI).Register(api)
	posts.NewHandler(postService).Register(api)
	comments.NewHandler(commentService, commentRepo).Register(api)
	replies.NewHandler(replyRepo, outboxService).Register(api)
	leads.NewHandler(leadRepo).Register(api)
	direct_messages.NewHandler(directMessageService).Register(api)

	return router
}

func (a *App) StartHTTPServer(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		a.Logger.Info("http server started", "addr", a.httpServer.Addr)
		errCh <- a.httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		a.Logger.Info("http server shutting down")
		if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

func (a *App) StartCommentSyncWorker(ctx context.Context) error {
	return a.commentSyncWorker.Run(ctx)
}

func (a *App) StartReplyTaskWorker(ctx context.Context) error {
	return a.replyTaskWorker.Run(ctx)
}

func (a *App) StartDirectMessageWorker(ctx context.Context) error {
	return a.directMessageWorker.Run(ctx)
}

func (a *App) StartOutboxWorker(ctx context.Context) error {
	return a.outboxWorker.Run(ctx)
}

func (a *App) StartTokenRefreshWorker(ctx context.Context) error {
	return a.tokenRefreshWorker.Run(ctx)
}
