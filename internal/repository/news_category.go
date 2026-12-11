package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
)

func (r *DBRepository) List(ctx context.Context) ([]model.NewsCategory, error) {
	const query = `
		SELECT id, code, name, description, is_paid
		FROM news_categories
		ORDER BY id ASC
	`

	rows, err := r.querier(ctx).Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query news categories: %w", err)
	}

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.NewsCategory])
	if err != nil {
		return nil, fmt.Errorf("collect news categories: %w", err)
	}

	return categories, nil
}
