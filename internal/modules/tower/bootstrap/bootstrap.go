package bootstrap

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/LiquidCats/libraries/cfg"
	"github.com/LiquidCats/libraries/graceful"
	"github.com/LiquidCats/paw/internal/kernel/ports"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/adapter/inbound/data/postgres"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/adapter/outbound/server"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/config"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/core/app/usecase"
	"github.com/LiquidCats/paw/pkg/clock"
	"github.com/LiquidCats/paw/pkg/fingerprint"
	"github.com/LiquidCats/paw/pkg/grpcx/middleware/stamp"
	"github.com/LiquidCats/paw/pkg/grpcx/middleware/validate"
	pawv1 "github.com/LiquidCats/paw/pkg/paw/v1"
)

const ModuleName = "tower"

func Bootstrap(ctx context.Context, logger ports.Logger, pool *pgxpool.Pool) {
	logger = logger.With(ports.Str("module", ModuleName))

	cfg, err := cfg.Load[config.Config](cfg.WithPrefix(ModuleName))
	if err != nil {
		logger.Panic("failed to load config", ports.Err(err))
	}

	// shortcut: plaintext gRPC to the enclave, switch to TLS / an attested channel before production
	policerConn, err := grpc.NewClient(cfg.Policer.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Panic("policer client", ports.Err(err))
	}
	defer policerConn.Close()

	notaryConn, err := grpc.NewClient(cfg.Notary.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Panic("notary client", ports.Err(err))
	}
	defer notaryConn.Close()

	queries := postgres.New(pool)

	createTower := usecase.NewCreateTower(
		logger,
		clock.NewClock(),
		fingerprint.NewSHA512(),
		pool,
		queries,
		pawv1.NewPolicerServiceClient(policerConn),
		pawv1.NewNotaryServiceClient(notaryConn),
	)

	towerServer := server.New(logger, createTower)

	logger.Info("server started")
	defer logger.Info("server stopped")

	err = graceful.WaitContext(
		ctx,
		graceful.Signals,
		graceful.GRPCRunner(
			towerServer,
			// Must stay first: handlers and later interceptors see the request rebuilt
			// from the signed body, never the gateway's copy.
			graceful.WithUnaryInterceptor(stamp.UnaryServerInterceptor()),
			graceful.WithUnaryInterceptor(validate.UnaryServerInterceptor()),
		),
	)
	if err != nil {
		logger.Panic("server", ports.Err(err))
	}
}
