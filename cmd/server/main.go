package main

import (
	"context"
	"log"

	"channel-gateway/internal/bootstrap"

	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	app, err := bootstrap.NewApp(ctx)
	if err != nil {
		log.Fatalf("bootstrap app: %v", err)
	}

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return app.StartHTTPServer(ctx)
	})
	g.Go(func() error {
		return app.StartCommentSyncWorker(ctx)
	})
	g.Go(func() error {
		return app.StartReplyTaskWorker(ctx)
	})
	g.Go(func() error {
		return app.StartDirectMessageWorker(ctx)
	})
	g.Go(func() error {
		return app.StartOutboxWorker(ctx)
	})
	g.Go(func() error {
		return app.StartTokenRefreshWorker(ctx)
	})

	go app.WaitForShutdown(cancel)

	if err := g.Wait(); err != nil {
		cancel()
		app.Logger.Error("server stopped with error", "error", err)
	}
}
