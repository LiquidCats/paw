package bootstrap

import (
	"context"
	"net/http"
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"github.com/LiquidCats/libraries/cfg"
	"github.com/LiquidCats/libraries/graceful"
	"github.com/LiquidCats/paw/internal/kernel/ports"
	"github.com/LiquidCats/paw/internal/modules/gateway/internal/adapter/inbound/middleware"
	"github.com/LiquidCats/paw/internal/modules/gateway/internal/config"
	"github.com/LiquidCats/paw/pkg/grpcx/middleware/stamp"
	pawv1 "github.com/LiquidCats/paw/pkg/paw/v1"
)

const ModuleName = "gateway"

func Bootstrap(ctx context.Context, logger ports.Logger) {
	logger = logger.With(ports.Str("module", ModuleName))

	cfg, err := cfg.Load[config.Config](cfg.WithPrefix("gateway"))
	if err != nil {
		logger.Panic("failed to load config", ports.Err(err))
	}

	mux := newMux()

	// shortcut: plaintext gRPC to the tower, assumes a private network;
	// switch to mTLS before exposing the gateway publicly.
	err = pawv1.RegisterTowerServiceHandlerFromEndpoint(ctx, mux, cfg.Tower.Addr, []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	})
	if err != nil {
		logger.Panic("failed to register tower handlers", ports.Err(err))
	}

	logger.Info("gateway started", ports.Str("port", cfg.Port), ports.Str("tower", cfg.Tower.Addr))
	defer logger.Info("gateway stopped")

	err = graceful.WaitContext(
		ctx,
		graceful.Signals,
		graceful.Server(middleware.Anonymize(mux, cfg.Tower.MaxBodyBytes), graceful.WithPort(cfg.Port)),
	)
	if err != nil {
		logger.Panic("server", ports.Err(err))
	}
}

// newMux builds a grpc-gateway mux that forwards only the stamps and the signed body to the tower.
func newMux() *runtime.ServeMux {
	return runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			UseProtoNames:  true,
			DiscardUnknown: true,
		}),
		// Forward only the stamps; every other client header is dropped.
		runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
			switch {
			case strings.EqualFold(key, stamp.HeaderAPIKey):
				return stamp.MetadataAPIKey, true
			case strings.EqualFold(key, stamp.HeaderWebAuthn):
				return stamp.MetadataWebAuthn, true
			}
			return "", false
		}),
		// grpc-gateway re-encodes JSON to protobuf, so pass the signed bytes through untouched.
		runtime.WithMetadata(func(_ context.Context, r *http.Request) metadata.MD {
			body := middleware.Body(r.Context())
			if len(body) == 0 {
				return nil
			}
			return metadata.Pairs(stamp.MetadataBody, string(body))
		}),
	)
}
