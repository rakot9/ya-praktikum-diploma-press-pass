package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
)

var (
	ErrNewsNotFound         = errors.New("news not found")
	ErrMissingNewsFilter    = errors.New("category or id is required")
	ErrSubscriptionRequired = errors.New("active subscription required")
	ErrAuthRequired         = errors.New("authentication required for paid news")
)

func (r *DBRepository) GetBrief(ctx context.Context, categoryCode, newsID string, userID *int64) (model.NewsBrief, error) {
	categoryCode = strings.TrimSpace(categoryCode)
	newsID = strings.TrimSpace(newsID)

	if categoryCode == "" && newsID == "" {
		return model.NewsBrief{}, ErrMissingNewsFilter
	}

	var (
		parsedUUID *uuid.UUID
		parsedID   *int64
	)

	if newsID != "" {
		if u, err := uuid.Parse(newsID); err == nil {
			parsedUUID = &u
		} else if idVal, err := strconv.ParseInt(newsID, 10, 64); err == nil {
			parsedID = &idVal
		} else {
			return model.NewsBrief{}, ErrNewsNotFound
		}
	}

	const query = `
		SELECT
			n.uuid::text AS uuid,
			c.code AS category_code,
			n.short_text,
			n.body,
			n.published_at,
			(
				NOT c.is_paid
				OR EXISTS (
					SELECT 1
					FROM subscriptions s
					WHERE s.category_id = c.id
					  AND s.user_id = $1
					  AND s.expires_at > now()
				)
			) AS full_available
		FROM news n
		JOIN news_categories c ON c.id = n.category_id
		WHERE ($2 = '' OR lower(c.code) = lower($2))
		  AND (
				($3::uuid IS NULL AND $4::bigint IS NULL)
				OR n.uuid = $3
				OR n.id = $4
		  )
		ORDER BY n.published_at DESC, n.id DESC
		LIMIT 1
	`

	rows, err := r.querier(ctx).Query(ctx, query, userID, categoryCode, parsedUUID, parsedID)
	if err != nil {
		return model.NewsBrief{}, fmt.Errorf("query news brief: %w", err)
	}

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.NewsBriefRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.NewsBrief{}, ErrNewsNotFound
		}
		return model.NewsBrief{}, fmt.Errorf("collect news brief: %w", err)
	}

	sourceText := strings.TrimSpace(row.Body)
	if sourceText == "" {
		sourceText = strings.TrimSpace(row.Summary)
	}

	return model.NewsBrief{
		ID:            row.UUID,
		Category:      row.CategoryCode,
		Title:         row.Summary,
		Brief:         truncateRunes(sourceText, 200),
		PublishedAt:   row.PublishedAt,
		FullAvailable: row.FullAvailable,
	}, nil
}

func (r *DBRepository) GetByID(ctx context.Context, newsID string, userID *int64) (model.NewsDetail, error) {
	newsID = strings.TrimSpace(newsID)
	if newsID == "" {
		return model.NewsDetail{}, ErrNewsNotFound
	}

	var (
		parsedUUID *uuid.UUID
		parsedID   *int64
	)

	if u, err := uuid.Parse(newsID); err == nil {
		parsedUUID = &u
	} else if idVal, err := strconv.ParseInt(newsID, 10, 64); err == nil {
		parsedID = &idVal
	} else {
		return model.NewsDetail{}, ErrNewsNotFound
	}

	const query = `
		SELECT
			n.uuid::text AS uuid,
			c.code AS category_code,
			n.short_text,
			n.body,
			c.is_paid,
			n.published_at,
			EXISTS (
				SELECT 1
				FROM subscriptions s
				WHERE s.category_id = c.id
				  AND s.user_id = $1
				  AND s.expires_at > now()
			) AS has_subscription
		FROM news n
		JOIN news_categories c ON c.id = n.category_id
		WHERE n.uuid = $2 OR n.id = $3
		LIMIT 1
	`

	rows, err := r.querier(ctx).Query(ctx, query, userID, parsedUUID, parsedID)
	if err != nil {
		return model.NewsDetail{}, fmt.Errorf("query news by id: %w", err)
	}

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.NewsDetailRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.NewsDetail{}, ErrNewsNotFound
		}
		return model.NewsDetail{}, fmt.Errorf("collect news by id: %w", err)
	}

	if row.IsPaid {
		if userID == nil {
			return model.NewsDetail{}, ErrAuthRequired
		}
		if !row.HasSubscription {
			return model.NewsDetail{}, ErrSubscriptionRequired
		}
	}

	return model.NewsDetail{
		ID:          row.UUID,
		Category:    row.CategoryCode,
		Title:       row.Summary,
		Body:        row.Body,
		IsPaid:      row.IsPaid,
		PublishedAt: row.PublishedAt,
	}, nil
}

// truncateRunes обрезает строку так, чтобы итоговая длина вместе с "..." не превышала maxRunes.
func truncateRunes(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}

	const ellipsis = "..."
	limit := maxRunes - utf8.RuneCountInString(ellipsis)
	if limit <= 0 {
		return ellipsis[:maxRunes]
	}

	runes := []rune(s)
	return strings.TrimSpace(string(runes[:limit])) + ellipsis
}
