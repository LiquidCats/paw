package main

import (
	"context"
	"os"

	"github.com/rs/zerolog"

	"github.com/LiquidCats/paw/internal/modules/gateway/bootstrap"
	"github.com/LiquidCats/paw/pkg/logs"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger := logs.NewZerologAdapter(
		os.Stdout,
		logs.WithCaller(),
		logs.WithStack(),
		logs.WithTimestamp(),
		logs.WithLevel(zerolog.DebugLevel),
	)

	bootstrap.Bootstrap(ctx, logger)
}
