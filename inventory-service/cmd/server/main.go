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

	"device-store/inventory-service/internal/config"
	"device-store/inventory-service/internal/database"
	"device-store/inventory-service/internal/server"

	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	if err := run(logger); err != nil {
		logger.Error(
			"inventory service stopped",
			"error", err,
		)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	if err := godotenv.Load(); err != nil {
		logger.Info(".env file not found; using environment variables")
	} else {
		logger.Info(".env file loaded successfully")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	logger.Info(
		"inventory service configuration loaded",
		"http_port", cfg.HTTPPort,
	)

	dbCtx, dbCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer dbCancel()

	db, err := database.Open(dbCtx, cfg.DBDSN)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer db.Close()

	logger.Info("inventory database connection established")

	router := server.NewRouter(db, logger)

	httpServer := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		logger.Info(
			"inventory service starting",
			"address", httpServer.Addr,
		)

		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed: %w", err)
		}

	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error(
			"graceful shutdown failed; forcing server close",
			"error", err,
		)

		if closeErr := httpServer.Close(); closeErr != nil {
			return fmt.Errorf("force close HTTP server: %w", closeErr)
		}
	}

	logger.Info("inventory service stopped")

	return nil
}
