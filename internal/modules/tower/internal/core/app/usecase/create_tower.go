package usecase

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rotisserie/eris"

	"github.com/LiquidCats/paw/internal/kernel/ports"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/adapter/inbound/data/postgres"
	pawv1 "github.com/LiquidCats/paw/pkg/paw/v1"
	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

type CreateTower struct {
	logger        ports.Logger
	clock         ports.Clock
	fingerprinter ports.Fingerprinter

	db      *pgxpool.Pool
	queries *postgres.Queries

	policer pawv1.PolicerServiceClient
	notary  pawv1.NotaryServiceClient
}

func NewCreateTower(
	logger ports.Logger,
	clock ports.Clock,
	fingerprinter ports.Fingerprinter,
	db *pgxpool.Pool,
	queries *postgres.Queries,
	policer pawv1.PolicerServiceClient,
	notary pawv1.NotaryServiceClient,
) *CreateTower {
	return &CreateTower{
		logger:        logger,
		clock:         clock,
		fingerprinter: fingerprinter,
		db:            db,
		queries:       queries,
		policer:       policer,
		notary:        notary,
	}
}

func (uc *CreateTower) Execute(
	ctx context.Context,
	req *commonv1.CreateTowerRequest,
	signed *commonv1.StampedBody,
) (*pawv1.ActivityResponse, error) {
	return nil, eris.New("create tower: not implemented")
}
