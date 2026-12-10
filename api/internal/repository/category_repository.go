package repository

import (
	"context"

	"local-market/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ListCategories(ctx context.Context, pool *pgxpool.Pool) ([]models.Category, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	rows, err := pool.Query(ctx, `SELECT id, name, slug FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Category])
	if err != nil {
		return nil, err
	}

	if categories == nil {
		categories = []models.Category{}
	}

	return categories, nil
}
