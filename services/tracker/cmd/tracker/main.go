package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cortez117/BFG-list/services/tracker/internal/api"
	"github.com/cortez117/BFG-list/services/tracker/internal/igdbservice"
	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// main only reports the outcome. The work happens in run, because os.Exit skips
// deferred calls: returning an error lets every defer in run clean up first.
func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("tracker-service stopped", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is not set")
	}

	// IGDB lookups go through igdb-service. The tracker starts and works without
	// it; only searching and importing fail.
	igdbURL := os.Getenv("IGDB_SERVICE_URL")
	if igdbURL == "" {
		igdbURL = "http://localhost:8081"
	}

	// Stop cleanly on Ctrl+C or when Docker sends SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := store.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	logger.Info("database ready")

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           api.NewRouter(store.New(pool), igdbservice.New(igdbURL), logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// The server runs in its own goroutine and reports failure on a channel.
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("tracker-service listening", "addr", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	// Wait for whichever happens first: the server failing, or a signal to stop.
	select {
	case err := <-serverErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
