package app

import (
	grpcapp "authgrpc/sso/internal/app/grpc"
	"authgrpc/sso/internal/services/auth"
	"authgrpc/sso/internal/storage/postgres"
	"context"
	"log/slog"
	"time"
)

type App struct {
	GRPCSrv *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	dsn string,
	tokenTTL time.Duration,
) *App {

	ctx := context.Background()
	storage, err := postgres.New(ctx, dsn)
	if err != nil {
		panic(err)
	}

	authService := auth.New(log, storage, storage, storage, tokenTTL)

	grpcApp := grpcapp.New(log, authService, grpcPort)

	return &App{
		GRPCSrv: grpcApp,
	}
}
