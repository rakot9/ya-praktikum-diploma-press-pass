package repository

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
)

var (
	ErrInvalidDepositAmount = errors.New("deposit amount must be positive")
	ErrBalanceOverflow      = errors.New("balance overflow")
)

func (r *DBRepository) GetLastByUserID(ctx context.Context, userID int64) (model.Balance, error) {
	const query = `
		SELECT id, user_id, operation, amount, balance_after, created_at
		FROM balance
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT 1
	`

	rows, err := r.querier(ctx).Query(ctx, query, userID)
	if err != nil {
		return model.Balance{}, fmt.Errorf("query last balance entry: %w", err)
	}

	entry, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.Balance])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Balance{UserID: userID}, nil
		}
		return model.Balance{}, fmt.Errorf("collect last balance entry: %w", err)
	}

	return entry, nil
}

func (r *DBRepository) GetUserSummary(ctx context.Context, userID int64) (model.UserBalanceSummary, error) {
	const query = `
		SELECT
			COALESCE((
				SELECT b.balance_after
				FROM balance b
				WHERE b.user_id = $1
				ORDER BY b.id DESC
				LIMIT 1
			), 0) AS current,
			COALESCE((
				SELECT SUM(b.amount)
				FROM balance b
				WHERE b.user_id = $1
				  AND b.operation = $2
			), 0)::BIGINT AS withdrawn,
			COALESCE((
				SELECT SUM(b.amount)
				FROM balance b
				WHERE b.user_id = $1
				  AND b.operation = $3
			), 0)::BIGINT AS deposited,
			(
				SELECT COUNT(*)
				FROM subscriptions s
				JOIN news_categories c ON c.id = s.category_id
				WHERE s.user_id = $1
				  AND (NOT c.is_paid OR s.expires_at > now())
			) AS active_subscriptions
	`

	rows, err := r.querier(ctx).Query(
		ctx,
		query,
		userID,
		model.BalanceOperationSubscriptionCharge,
		model.BalanceOperationDeposit,
	)
	if err != nil {
		return model.UserBalanceSummary{}, fmt.Errorf("query user balance summary: %w", err)
	}

	summary, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.UserBalanceSummary])
	if err != nil {
		return model.UserBalanceSummary{}, fmt.Errorf("collect user balance summary: %w", err)
	}

	return summary, nil
}

func (r *DBRepository) Deposit(ctx context.Context, userID, amount int64) (model.Balance, error) {
	if amount <= 0 {
		return model.Balance{}, ErrInvalidDepositAmount
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.Balance{}, fmt.Errorf("begin deposit tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Блокируем строку пользователя для защиты от гонки при параллельных операциях с балансом
	var lockedUserID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedUserID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Balance{}, ErrUserNotFound
		}
		return model.Balance{}, fmt.Errorf("lock user for deposit: %w", err)
	}

	var currentBalance int64
	err = tx.QueryRow(ctx, `
		SELECT balance_after
		FROM balance
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT 1
	`, userID).Scan(&currentBalance)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return model.Balance{}, fmt.Errorf("get current balance: %w", err)
	}

	if currentBalance > math.MaxInt64-amount {
		return model.Balance{}, ErrBalanceOverflow
	}
	newBalance := currentBalance + amount

	rows, err := tx.Query(ctx, `
		INSERT INTO balance (user_id, operation, amount, balance_after)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, operation, amount, balance_after, created_at
	`, userID, model.BalanceOperationDeposit, amount, newBalance)
	if err != nil {
		return model.Balance{}, fmt.Errorf("insert deposit entry: %w", err)
	}

	entry, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.Balance])
	if err != nil {
		return model.Balance{}, fmt.Errorf("collect deposit entry: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Balance{}, fmt.Errorf("commit deposit tx: %w", err)
	}

	return entry, nil
}
