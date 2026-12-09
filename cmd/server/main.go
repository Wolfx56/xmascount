// Xmascount is a self-hosted Christmas gift and meal organizer: Go/Gin API,
// embedded Vue front end, SQLite storage and Keycloak authentication.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/config"
	"github.com/Wolfx56/xmascount/internal/httpapi"
	"github.com/Wolfx56/xmascount/internal/store"
	"github.com/Wolfx56/xmascount/internal/version"
)

func main() {
	addr := flag.String("addr", envOr("XMAS_ADDR", ":8080"), "listen address (env XMAS_ADDR)")
	dbPath := flag.String("db", envOr("XMAS_DB", "./data/xmascount.db"), "SQLite database path (env XMAS_DB)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.Version)
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "configuration error:", err)
		os.Exit(2)
	}
	cfg.Addr = *addr
	cfg.DBPath = *dbPath

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	gin.SetMode(gin.ReleaseMode)
	if err := run(cfg, logger); err != nil {
		logger.Error("fatal error", "error", err.Error())
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func run(cfg config.Config, logger *slog.Logger) error {
	startupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	if err := st.DeleteExpiredSessions(startupCtx); err != nil {
		logger.Warn("could not purge expired sessions", "error", err.Error())
	}
	if cfg.AuthMode == config.AuthNone {
		if _, err := st.EnsureDevMember(startupCtx); err != nil {
			return fmt.Errorf("prepare dev member: %w", err)
		}
		logger.Warn("authentication is disabled (dev mode): every request is admin")
	}

	authService := auth.New(auth.Options{Config: cfg, Store: st, Logger: logger})
	router := httpapi.New(st, authService, logger)

	srv := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	logger.Info("xmascount started",
		"addr", listener.Addr().String(),
		"db", cfg.DBPath,
		"base_url", cfg.BaseURL,
		"auth_mode", cfg.AuthMode,
		"version", version.Version,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(listener) }()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
