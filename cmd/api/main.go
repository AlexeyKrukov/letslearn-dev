package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"letslearn/internal/auth"
	"letslearn/internal/client"
	"letslearn/internal/database"
	"letslearn/internal/service"
	"letslearn/internal/transport"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := database.Connect(startupCtx, database.ConfigFromEnv())
	if err != nil {
		cancelStartup()
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	if err := database.Migrate(database.ConfigFromEnv().DSN()); err != nil {
		cancelStartup()
		pool.Close()
		logger.Error("database migration failed", "error", err)
		os.Exit(1)
	}
	cancelStartup()
	defer pool.Close()

	cookieSecure := true
	if value := os.Getenv("COOKIE_SECURE"); value != "" {
		cookieSecure, err = strconv.ParseBool(value)
		if err != nil {
			logger.Error("invalid COOKIE_SECURE", "error", err)
			os.Exit(1)
		}
	}

	authService, err := auth.NewService(auth.NewPostgresStore(pool), 7*24*time.Hour)
	if err != nil {
		logger.Error("auth service initialization failed", "error", err)
		os.Exit(1)
	}
	piClient := client.NewPiClient("roles", "/root")
	tutorRegistry := service.NewTutorRegistry(piClient)
	handler := transport.NewHandler(tutorRegistry)
	authHandler := transport.NewAuthHandler(authService, cookieSecure, logger)
	router := transport.NewRouter(handler, authHandler)

	maintenanceCtx, stopMaintenance := context.WithCancel(context.Background())
	defer stopMaintenance()
	go runMaintenance(maintenanceCtx, logger, authService, tutorRegistry)

	srv := &http.Server{
		Addr:         ":8086",
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("starting http server", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	stopMaintenance()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("server stopped")
}

func runMaintenance(ctx context.Context, logger *slog.Logger, authService *auth.Service, registry *service.TutorRegistry) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := authService.MarkExpiredSessions(ctx); err != nil {
				logger.Error("session cleanup failed", "error", err)
			}
			registry.EvictIdle(24 * time.Hour)
		case <-ctx.Done():
			return
		}
	}
}
