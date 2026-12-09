package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/fidelis27/secretaria-backend/internal/adapters/postgres"
	applicationbootstrap "github.com/fidelis27/secretaria-backend/internal/application/bootstrap"
	"github.com/fidelis27/secretaria-backend/internal/platform/config"
	"github.com/fidelis27/secretaria-backend/migrations"
)

func main() {
	appConfig, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}
	database, err := postgres.Open(appConfig)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := migrations.Apply(context.Background(), database.SQLDB()); err != nil {
		slog.Error("failed to apply migrations", "error", err)
		os.Exit(1)
	}

	bootstrapService := applicationbootstrap.NewService(postgres.NewBootstrapRepository(database))
	if _, err := bootstrapService.EnsureFirstSuperAdmin(context.Background(), appConfig.BootstrapSuperAdminEmail); err != nil {
		slog.Error("failed to bootstrap first superadmin", "error", err)
		os.Exit(1)
	}
	slog.Info("database migrations applied")
}
