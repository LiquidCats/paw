package server

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LiquidCats/libraries/graceful"
	"github.com/LiquidCats/paw/internal/kernel/ports"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/core/app/usecase"
	"github.com/LiquidCats/paw/pkg/grpcx/middleware/stamp"
	pawv1 "github.com/LiquidCats/paw/pkg/paw/v1"
	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

var _ pawv1.TowerServiceServer = (*Server)(nil)
var _ graceful.GRPCAttacher = (*Server)(nil)

type Server struct {
	pawv1.UnimplementedTowerServiceServer

	logger      ports.Logger
	createTower *usecase.CreateTower
}

func New(
	logger ports.Logger,
	createTower *usecase.CreateTower,
) *Server {
	return &Server{
		logger:      logger,
		createTower: createTower,
	}
}

// AttachToGRPC implements [graceful.GRPCAttacher].
func (s *Server) AttachToGRPC(reg grpc.ServiceRegistrar) {
	pawv1.RegisterTowerServiceServer(reg, s)
}

// CreateTower implements [pawv1.TowerServiceServer].
func (s *Server) CreateTower(ctx context.Context, in *commonv1.CreateTowerRequest) (*pawv1.ActivityResponse, error) {
	return withStamp(s.createTower.Execute)(ctx, in)
}

type useCase[Req, Res any] func(context.Context, Req, *commonv1.StampedBody) (Res, error)
type handler[Req, Res any] func(context.Context, Req) (Res, error)

func withStamp[Req, Res any](fn useCase[Req, Res]) handler[Req, Res] {
	return func(ctx context.Context, req Req) (res Res, err error) {
		s, ok := stamp.FromContext(ctx)
		if !ok {
			return res, status.Error(codes.Unauthenticated, "missing stamp")
		}
		res, err = fn(ctx, req, s)
		if err != nil {
			return res, err
		}

		return res, nil
	}
}
