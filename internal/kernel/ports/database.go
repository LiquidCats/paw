package ports

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type TxBiginner[Tx pgx.Tx] interface {
	BeginTx(ctx context.Context, opts ...pgx.TxOptions) (Tx, error)
}
