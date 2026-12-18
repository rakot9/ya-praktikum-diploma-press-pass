package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
)

var ErrUserAlreadyExists = errors.New("user already exists")
var ErrUserNotFound = errors.New("user not found")
var ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")

func (r *DBRepository) Create(ctx context.Context, email, passwordHash string) (model.User, error) {
	const query = `
		INSERT INTO users (email, password)
		VALUES ($1, $2)
		RETURNING id, uuid, email, password, token, refresh_token, expired_at, created_at
	`

	rows, err := r.pool.Query(ctx, query, email, passwordHash)
	if err != nil {
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.User])
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.User{}, ErrUserAlreadyExists
		}
		return model.User{}, fmt.Errorf("collect created user: %w", err)
	}

	return user, nil
}

func (r *DBRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	const query = `
		SELECT id, uuid, email, password, token, refresh_token, expired_at, created_at
		FROM users
		WHERE lower(btrim(email)) = lower(btrim($1))
	`

	rows, err := r.querier(ctx).Query(ctx, query, email)
	if err != nil {
		return model.User{}, fmt.Errorf("query user by email: %w", err)
	}

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.User])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}
		return model.User{}, fmt.Errorf("collect user by email: %w", err)
	}

	return user, nil
}

func (r *DBRepository) UpdateTokens(ctx context.Context, userID int64, token, refreshToken string, expiredAt time.Time) error {
	const query = `
		UPDATE users
		SET token = $2,
		    refresh_token = $3,
		    expired_at = $4
		WHERE id = $1
	`

	tag, err := r.querier(ctx).Exec(ctx, query, userID, token, refreshToken, expiredAt)
	if err != nil {
		return fmt.Errorf("update user tokens: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *DBRepository) GetByToken(ctx context.Context, token string) (model.User, error) {
	const query = `
		SELECT id, uuid, email, password, token, refresh_token, expired_at, created_at
		FROM users
		WHERE token = $1
	`

	rows, err := r.querier(ctx).Query(ctx, query, token)
	if err != nil {
		return model.User{}, fmt.Errorf("query user by token: %w", err)
	}

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.User])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}
		return model.User{}, fmt.Errorf("collect user by token: %w", err)
	}

	return user, nil
}

func (r *DBRepository) RefreshTokens(
	ctx context.Context,
	oldRefreshToken, newToken, newRefreshToken string,
	newExpiredAt time.Time,
) error {
	const query = `
		UPDATE users
		SET token = $2,
		    refresh_token = $3,
		    expired_at = $4
		WHERE refresh_token = $1
		  AND expired_at IS NOT NULL
		  AND expired_at > now()
	`

	tag, err := r.pool.Exec(ctx, query, oldRefreshToken, newToken, newRefreshToken, newExpiredAt)
	if err != nil {
		return fmt.Errorf("rotate user tokens: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidRefreshToken
	}

	return nil
}
