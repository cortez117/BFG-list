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

	"github.com/cortez117/BFG-list/services/igdb/internal/api"
	"github.com/cortez117/BFG-list/services/igdb/internal/igdb"
	"github.com/cortez117/BFG-list/services/igdb/internal/twitch"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// Without credentials the service still starts, and says so when asked for a
	// game. The rest of BFG works without IGDB.
	clientID, secret := os.Getenv("TWITCH_CLIENT_ID"), os.Getenv("TWITCH_CLIENT_SECRET")
	if clientID == "" || secret == "" {
		logger.Warn("TWITCH_CLIENT_ID or TWITCH_CLIENT_SECRET is not set: IGDB lookups will fail")
	}
	tokens := twitch.NewTokenSource(clientID, secret, twitch.DefaultTokenURL)
	client := igdb.NewClient(clientID, igdb.DefaultBaseURL, tokens)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           api.NewRouter(client, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Stop cleanly on Ctrl+C or when Docker sends SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("igdb-service listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}
}
