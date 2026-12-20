package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/application"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/infrastructure/sqlite"
	httpapi "github.com/Mineru98/samsara-toy/apps/backend/internal/interfaces/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	port := envOrDefault("PORT", "8080")
	dbPath := envOrDefault("DB_PATH", "./data/trello.db")
	seedDemo := envBool("SEED_DEMO", true)
	allowedOrigins := strings.Split(
		envOrDefault("CORS_ALLOW_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"),
		",",
	)
	serverURL := envOrDefault("SERVER_URL", "http://localhost:"+port)

	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			slog.Warn("failed to close sqlite db", "error", closeErr)
		}
	}()

	if err := sqlite.Migrate(ctx, db); err != nil {
		return err
	}

	if seedDemo {
		if err := sqlite.SeedDemoIfNeeded(ctx, db); err != nil {
			return err
		}
	}

	boardRepo := sqlite.NewBoardRepository(db)
	columnRepo := sqlite.NewColumnRepository(db)
	cardRepo := sqlite.NewCardRepository(db)

	boardService := application.NewBoardService(boardRepo, columnRepo, cardRepo)
	columnService := application.NewColumnService(columnRepo)
	cardService := application.NewCardService(cardRepo)

	engine, _ := httpapi.NewRouter(
		httpapi.Config{
			AllowedOrigins: allowedOrigins,
			ServerURL:      serverURL,
			ReleaseMode:    envBool("GIN_RELEASE", false),
			EnableLogger:   true,
		},
		boardService,
		columnService,
		cardService,
	)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	shutdownErr := make(chan error, 1)
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdownErr <- srv.Shutdown(shutdownCtx)
	}()

	slog.Info("starting trello backend",
		"addr", srv.Addr,
		"dbPath", dbPath,
		"docs", serverURL+"/docs",
		"openapi", serverURL+"/openapi.json",
	)

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return <-shutdownErr
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return parsed
}
