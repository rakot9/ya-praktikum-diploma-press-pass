package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/util/txctx"
)

var ErrShortURLConflict = errors.New("short url already exists")

type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type DBRepository struct {
	pool *pgxpool.Pool
}

func NewDBRepository(pool *pgxpool.Pool) (*DBRepository, error) {
	return &DBRepository{
		pool: pool,
	}, nil
}

func (r *DBRepository) querier(ctx context.Context) Querier {
	if tx, ok := txctx.TxFromCtx(ctx); ok {
		// идём в транзакции
		return tx
	}
	// транзакции нет — работаем с пулом напрямую
	return r.pool
}

func (r *DBRepository) Close() error {
	defer r.pool.Close()
	return nil
}
