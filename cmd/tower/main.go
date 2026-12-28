package main

import (
	"context"
	"os"

	"github.com/LiquidCats/libraries/cfg"
	"github.com/LiquidCats/libraries/db/v3/postgres"
	"github.com/LiquidCats/paw/internal/config"
	"github.com/LiquidCats/paw/internal/kernel/ports"
	"github.com/LiquidCats/paw/internal/modules/tower/bootstrap"
	"github.com/LiquidCats/paw/internal/modules/tower/migrations"
	"github.com/LiquidCats/paw/pkg/logs"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pgCfg, err := cfg.Load[config.PostgresConfig](cfg.WithPrefix("database"))
	if err != nil {
		panic(err)
	}
	zerologCfg, err := cfg.Load[config.ZerologConfig](cfg.WithPrefix("logging"))
	if err != nil {
		panic(err)
	}

	logger := logs.NewZerologAdapter(
		os.Stdout,
		logs.WithCaller(),
		logs.WithStack(),
		logs.WithTimestamp(),
		logs.WithLevel(zerologCfg.Level),
	)

	pgOpts := []postgres.ConnectionOption{
		postgres.WithHost(pgCfg.Host),
		postgres.WithPort(pgCfg.Port),
		postgres.WithDatabase(pgCfg.Database),
		postgres.WithUser(pgCfg.User),
		postgres.WithPassword(string(pgCfg.Password)),
	}
	if !pgCfg.SSL {
		pgOpts = append(pgOpts, postgres.WithDisableSSL())
	}

	pool, err := postgres.Connect(ctx, pgOpts...)
	if err != nil {
		logger.Panic("connect to database", ports.Err(err))
	}
	defer pool.Close()

	logger.Info("connected to database")

	if err = postgres.MigrateUp(ctx, pool, migrations.FS); err != nil {
		logger.Panic("database migration failed", ports.Err(err))
	}
	logger.Info("database migrated")

	bootstrap.Bootstrap(ctx, logger, pool)
}
