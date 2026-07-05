// Command statly is the Statly server: it ingests usage aggregates from
// clients, serves the query/stats API, and hosts the web dashboard.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/linusthoreson/statly/server/internal/auth"
	"github.com/linusthoreson/statly/server/internal/config"
	"github.com/linusthoreson/statly/server/internal/crypto"
	"github.com/linusthoreson/statly/server/internal/httpapi"
	"github.com/linusthoreson/statly/server/internal/store"
	"github.com/linusthoreson/statly/shared"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()

	if err := run(cfg); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	// Connect + migrate (retry briefly so we tolerate Postgres still starting).
	st, err := connectWithRetry(ctx, cfg.DatabaseURL, 30*time.Second)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}
	if err := bootstrapAdmin(ctx, st, cfg); err != nil {
		return err
	}

	// Field-level encryption for opt-in sensitive text.
	if cfg.SecretKey == "" {
		slog.Warn("STATLY_SECRET_KEY is empty: sensitive text fields will be stored unencrypted")
	} else if len(cfg.SecretKey) < 16 {
		slog.Warn("STATLY_SECRET_KEY is short; use at least 32 random bytes (openssl rand -base64 48)")
	}
	cipher, err := crypto.New(cfg.SecretKey)
	if err != nil {
		return err
	}
	st.SetCipher(cipher)

	// Background data retention.
	if cfg.RetentionDays > 0 {
		go runRetention(ctx, st, cfg.RetentionDays)
	}

	validator, err := shared.NewIngestValidator()
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           httpapi.NewRouter(cfg, st, validator),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("statly server listening", "addr", cfg.ListenAddr, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func connectWithRetry(ctx context.Context, dsn string, timeout time.Duration) (*store.Store, error) {
	deadline := time.Now().Add(timeout)
	for {
		st, err := store.New(ctx, dsn)
		if err == nil {
			return st, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return nil, err
		}
		slog.Warn("waiting for database", "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// runRetention purges data older than retentionDays once at startup and daily
// thereafter, until ctx is cancelled.
func runRetention(ctx context.Context, st *store.Store, retentionDays int) {
	purge := func() {
		cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour)
		if err := st.PurgeOlderThan(ctx, cutoff); err != nil {
			slog.Error("retention purge failed", "err", err)
		} else {
			slog.Info("retention purge complete", "cutoff", cutoff.Format(time.RFC3339))
		}
	}
	purge()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			purge()
		}
	}
}

// bootstrapAdmin creates the first admin from env on first run only.
func bootstrapAdmin(ctx context.Context, st *store.Store, cfg config.Config) error {
	n, err := st.AdminCount(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		slog.Warn("no admin exists and STATLY_ADMIN_EMAIL/PASSWORD not set; dashboard login unavailable until one is created")
		return nil
	}
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	if _, err := st.CreateAdmin(ctx, cfg.AdminEmail, hash); err != nil {
		return err
	}
	slog.Info("bootstrapped admin account", "email", cfg.AdminEmail)
	return nil
}
