package bootstrap

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func (a *App) WaitForShutdown(cancel context.CancelFunc) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	a.Logger.Info("shutdown signal received")
	cancel()
}
