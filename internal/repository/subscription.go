package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
)

var (
	ErrAlreadyChargedThisMonth = errors.New("subscription has already been charged within the last month")
	ErrNoActiveSubscriptions   = errors.New("no active paid subscriptions found")
	ErrCategoryNotFound        = errors.New("category not found")
	ErrSubscriptionAlreadyPaid = errors.New("subscription is already active")
)

func (r *DBRepository) ChargeMonthly(ctx context.Context, userID int64, categoryFilter string) (model.ChargeSubscriptionsResult, error) {
	categoryFilter = strings.TrimSpace(categoryFilter)

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.ChargeSubscriptionsResult{}, fmt.Errorf("begin charge tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Блокируем пользователя от параллельных операций с балансом и подписками
	var lockedID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ChargeSubscriptionsResult{}, ErrUserNotFound
		}
		return model.ChargeSubscriptionsResult{}, fmt.Errorf("lock user: %w", err)
	}

	// Получаем текущий баланс пользователя
	var currentBalance int64
	err = tx.QueryRow(ctx, `
		SELECT balance_after
		FROM balance
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT 1
	`, userID).Scan(&currentBalance)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return model.ChargeSubscriptionsResult{}, fmt.Errorf("get current balance: %w", err)
	}

	// Получаем активные платные подписки пользователя (все или по конкретной категории)
	rows, err := tx.Query(ctx, `
		SELECT
			s.id AS subscription_id,
			c.code AS category_code,
			c.price,
			s.expires_at,
			s.last_charged_at
		FROM subscriptions s
		JOIN news_categories c ON c.id = s.category_id
		WHERE s.user_id = $1
		  AND s.status = 'ACTIVE'
		  AND c.is_paid = true
		  AND ($2 = '' OR lower(c.code) = lower($2))
		ORDER BY s.id ASC
		FOR UPDATE OF s
	`, userID, categoryFilter)
	if err != nil {
		return model.ChargeSubscriptionsResult{}, fmt.Errorf("query active subscriptions: %w", err)
	}

	subs, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.ActiveSubRow])
	if err != nil {
		return model.ChargeSubscriptionsResult{}, fmt.Errorf("collect active subscriptions: %w", err)
	}

	if len(subs) == 0 {
		return model.ChargeSubscriptionsResult{}, ErrNoActiveSubscriptions
	}

	now := time.Now().UTC()
	oneMonthAgo := now.AddDate(0, -1, 0)

	// Проверка: списание по подписке допускается не чаще 1 раза в месяц
	for _, sub := range subs {
		if sub.LastChargedAt != nil && sub.LastChargedAt.After(oneMonthAgo) {
			return model.ChargeSubscriptionsResult{}, ErrAlreadyChargedThisMonth
		}
	}

	chargedItems := make([]model.ChargedSubscriptionItem, 0, len(subs))
	var totalCharged int64

	for _, sub := range subs {
		if currentBalance >= sub.Price {
			currentBalance -= sub.Price
			totalCharged += sub.Price

			// Продлеваем подписку на 1 месяц от текущей даты окончания или от текущего момента
			baseTime := now
			if sub.ExpiresAt != nil && sub.ExpiresAt.After(now) {
				baseTime = *sub.ExpiresAt
			}
			newExpiresAt := baseTime.AddDate(0, 1, 0)

			if sub.Price > 0 {
				_, err := tx.Exec(ctx, `
					INSERT INTO balance (user_id, operation, amount, balance_after)
					VALUES ($1, $2, $3, $4)
				`, userID, model.BalanceOperationSubscriptionCharge, sub.Price, currentBalance)
				if err != nil {
					return model.ChargeSubscriptionsResult{}, fmt.Errorf("insert balance charge: %w", err)
				}
			}

			_, err := tx.Exec(ctx, `
				UPDATE subscriptions
				SET status = 'ACTIVE',
				    expires_at = $2,
				    last_charged_at = $3
				WHERE id = $1
			`, sub.SubscriptionID, newExpiresAt, now)
			if err != nil {
				return model.ChargeSubscriptionsResult{}, fmt.Errorf("update active subscription: %w", err)
			}

			chargedItems = append(chargedItems, model.ChargedSubscriptionItem{
				Category: sub.CategoryCode,
				Sum:      sub.Price,
				Status:   model.SubscriptionStatusActive,
			})
		} else {
			// Недостаточно средств — переводим подписку в SUSPENDED
			_, err := tx.Exec(ctx, `
				UPDATE subscriptions
				SET status = 'SUSPENDED'
				WHERE id = $1
			`, sub.SubscriptionID)
			if err != nil {
				return model.ChargeSubscriptionsResult{}, fmt.Errorf("suspend subscription: %w", err)
			}

			chargedItems = append(chargedItems, model.ChargedSubscriptionItem{
				Category: sub.CategoryCode,
				Sum:      0,
				Status:   model.SubscriptionStatusSuspended,
			})
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return model.ChargeSubscriptionsResult{}, fmt.Errorf("commit charge tx: %w", err)
	}

	return model.ChargeSubscriptionsResult{
		Charged:        chargedItems,
		TotalCharged:   totalCharged,
		CurrentBalance: currentBalance,
	}, nil
}

func (r *DBRepository) CreateSubscription(ctx context.Context, categoryCode string, userID *int64, sessionID *uuid.UUID,
) (model.CreateSubscriptionResponse, error) {
	categoryCode = strings.TrimSpace(categoryCode)
	if categoryCode == "" {
		return model.CreateSubscriptionResponse{}, ErrCategoryNotFound
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.CreateSubscriptionResponse{}, fmt.Errorf("begin create subscription tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	rows, err := tx.Query(ctx, `
		SELECT id, code, is_paid, price
		FROM news_categories
		WHERE lower(code) = lower($1)
	`, categoryCode)
	if err != nil {
		return model.CreateSubscriptionResponse{}, fmt.Errorf("query category: %w", err)
	}

	cat, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.CategoryInfoRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.CreateSubscriptionResponse{}, ErrCategoryNotFound
		}
		return model.CreateSubscriptionResponse{}, fmt.Errorf("collect category: %w", err)
	}

	now := time.Now()
	nextChargeAt := nextMonthStart(now)

	// Бесплатная категория активируется сразу без списания
	if !cat.IsPaid || cat.Price == 0 {
		if err := upsertSubscription(ctx, tx, userID, sessionID, cat.ID, model.SubscriptionStatusActive, nil, nil); err != nil {
			return model.CreateSubscriptionResponse{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return model.CreateSubscriptionResponse{}, fmt.Errorf("commit free subscription: %w", err)
		}
		return model.CreateSubscriptionResponse{
			Category:         cat.Code,
			Status:           model.SubscriptionStatusActive,
			SubscriptionCost: 0,
			NextChargeAt:     nextChargeAt,
		}, nil
	}

	// Для анонимного пользователя оформляем подписку со статусом PENDING_PAYMENT на session_id
	if userID == nil {
		if err := upsertSubscription(ctx, tx, nil, sessionID, cat.ID, model.SubscriptionStatusPendingPayment, nil, nil); err != nil {
			return model.CreateSubscriptionResponse{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return model.CreateSubscriptionResponse{}, fmt.Errorf("commit anonymous subscription: %w", err)
		}
		return model.CreateSubscriptionResponse{
			Category:         cat.Code,
			Status:           model.SubscriptionStatusPendingPayment,
			SubscriptionCost: cat.Price,
			NextChargeAt:     nextChargeAt,
		}, nil
	}

	// Авторизованный пользователь: блокируем запись пользователя для проверки баланса
	var lockedID int64

	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, *userID).Scan(&lockedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.CreateSubscriptionResponse{}, ErrUserNotFound
		}
		return model.CreateSubscriptionResponse{}, fmt.Errorf("lock user: %w", err)
	}

	// Проверяем, нет ли уже активной подписки
	var existingStatus string
	var existingExpires *time.Time

	err = tx.QueryRow(ctx, `
		SELECT status, expires_at
		FROM subscriptions
		WHERE user_id = $1 AND category_id = $2
		FOR UPDATE
	`, *userID, cat.ID).Scan(&existingStatus, &existingExpires)

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return model.CreateSubscriptionResponse{}, fmt.Errorf("check existing subscription: %w", err)
	}

	if err == nil && existingStatus == string(model.SubscriptionStatusActive) && existingExpires != nil && existingExpires.After(now) {
		return model.CreateSubscriptionResponse{}, ErrSubscriptionAlreadyPaid
	}

	var currentBalance int64
	err = tx.QueryRow(ctx, `
		SELECT balance_after
		FROM balance
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT 1
	`, *userID).Scan(&currentBalance)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return model.CreateSubscriptionResponse{}, fmt.Errorf("get balance: %w", err)
	}

	status := model.SubscriptionStatusPendingPayment
	var expiresAt *time.Time
	var chargedAt *time.Time

	if currentBalance >= cat.Price {
		newBalance := currentBalance - cat.Price
		_, err := tx.Exec(ctx, `
			INSERT INTO balance (user_id, operation, amount, balance_after)
			VALUES ($1, $2, $3, $4)
		`, *userID, model.BalanceOperationSubscriptionCharge, cat.Price, newBalance)
		if err != nil {
			return model.CreateSubscriptionResponse{}, fmt.Errorf("insert subscription charge: %w", err)
		}

		exp := now.AddDate(0, 1, 0)
		status = model.SubscriptionStatusActive
		expiresAt = &exp
		chargedAt = &now
		nextChargeAt = exp
	}

	if err := upsertSubscription(ctx, tx, userID, nil, cat.ID, status, expiresAt, chargedAt); err != nil {
		return model.CreateSubscriptionResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.CreateSubscriptionResponse{}, fmt.Errorf("commit user subscription: %w", err)
	}

	return model.CreateSubscriptionResponse{
		Category:         cat.Code,
		Status:           status,
		SubscriptionCost: cat.Price,
		NextChargeAt:     nextChargeAt,
	}, nil
}

func upsertSubscription(
	ctx context.Context,
	tx pgx.Tx,
	userID *int64,
	sessionID *uuid.UUID,
	categoryID int64,
	status model.SubscriptionStatus,
	expiresAt *time.Time,
	lastChargedAt *time.Time,
) error {
	if userID != nil {
		_, err := tx.Exec(ctx, `
			INSERT INTO subscriptions (user_id, category_id, status, expires_at, last_charged_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id, category_id) DO UPDATE
			SET status = EXCLUDED.status,
			    expires_at = EXCLUDED.expires_at,
			    last_charged_at = COALESCE(EXCLUDED.last_charged_at, subscriptions.last_charged_at)
		`, *userID, categoryID, status, expiresAt, lastChargedAt)
		if err != nil {
			return fmt.Errorf("upsert user subscription: %w", err)
		}
		return nil
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO subscriptions (session_id, category_id, status, expires_at, last_charged_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (session_id, category_id) WHERE session_id IS NOT NULL AND user_id IS NULL DO UPDATE
		SET status = EXCLUDED.status,
		    expires_at = EXCLUDED.expires_at
	`, *sessionID, categoryID, status, expiresAt, lastChargedAt)
	if err != nil {
		return fmt.Errorf("upsert session subscription: %w", err)
	}
	return nil
}

func nextMonthStart(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m+1, 1, 0, 0, 0, 0, t.Location())
}
