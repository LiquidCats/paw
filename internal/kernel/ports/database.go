package ports

import (
	"context"

	"github.com/LiquidCats/libraries/db/v3/postgres"
)

type Transactioner[Q any] interface {
	Transactional(ctx context.Context, f func(context.Context, Q) error, opts ...postgres.TxOption) error
}
