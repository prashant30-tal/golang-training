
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

	"github.com/joho/godotenv"

	"device-store/customer-service/internal/auth"
	"device-store/customer-service/internal/config"
	"device-store/customer-service/internal/database"
	"device-store/customer-service/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("customer service stopped with error",
			"error", err,
		)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {

	// 1. Load environment variables from .env
	if err := godotenv.Load(); err != nil {
		logger.Warn("No .env file found; using system environment variables")
	} else {
		logger.Info(".env file loaded successfully")
	}

	// 2. Load application configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger.Info("application configuration loaded",
		"http_port", cfg.HTTPPort,
	)

	// 7. Create context that listens for shutdown signals
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 3. Initialize MySQL connection
	db, err := database.Open(ctx, cfg.DBDSN)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("failed to close database connection",
				"error", err,
			)
		}
	}()

	logger.Info("database connection established")

	// 4. Initialize JWT token service
	tokenService, err := auth.NewTokenService(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		24*time.Hour,
	)
	if err != nil {
		return fmt.Errorf("initialize JWT service: %w", err)
	}

	// 5. Initialize Gin router
	logger.Info("initializing Gin router")

	router := server.NewRouter(db, logger, tokenService)

	if router == nil {
		return fmt.Errorf("failed to initialize Gin router: router is nil")
	}
	
	logger.Info("Gin router initialized successfully")

	// 6. Configure HTTP server
	httpServer := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}


	// 8. Start HTTP server in a separate goroutine
	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("customer service starting",
			"address", httpServer.Addr,
		)

		serverErrors <- httpServer.ListenAndServe()

		logger.Info("ListenAndServe returned",
        "error", err,
    	)
	}()

	// 9. Wait for server failure or shutdown signal
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed: %w", err)
		}

	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	// 10. Gracefully shut down the HTTP server
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed; forcing close",
			"error", err,
		)

		if closeErr := httpServer.Close(); closeErr != nil {
			return fmt.Errorf("force close HTTP server: %w", closeErr)
		}
	}

	logger.Info("customer service stopped gracefully")

	return nil
}
