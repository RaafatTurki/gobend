package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"gobend/modules/root"
	"gobend/utils"
)

func main() {
	_ = utils.New()

	cfg, err := utils.Load()
	if err != nil {
		fatal("config load failed", err)
	}

	switch cfg.Target {
	case "prod":
		gin.SetMode(gin.ReleaseMode)
	case "dev":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	srv := &http.Server{
		Addr:         cfg.HttpAddr,
		Handler:      root.Router(),
		ReadTimeout:  cfg.HttpReadTimeout,
		WriteTimeout: cfg.HttpWriteTimeout,
		IdleTimeout:  cfg.HttpIdleTimeout,
	}

	go func() {
		slog.Info("booting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fatal("boot failed", err)
		}
	}()

	sig := <-sigCh
	slog.Info("shutdown signal", "signal", sig.String())
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownGrace)
	defer cancel()

	slog.Info("shutdown init", "grace", cfg.ShutdownGrace.String())
	start := time.Now()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown duration", "duration", time.Since(start).String())
		fatal("server shutdown failed", err)
	}
	slog.Info("shutdown done", "duration", time.Since(start).String())
}

func fatal(msg string, err error) {
	slog.Error(msg, "err", err)
	os.Exit(1)
}
