package repository

import (
	"context"
	"errors"

	"local-market/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const MaxImagesPerProduct = 5

var (
	ErrImageLimit  = errors.New("image limit reached")
	ErrImageExists = errors.New("image already added")
)

const imageColumns = `id, product_id, object_key, position, created_at`

// AddProductImage appends an image at the next position. The HAVING clause makes
// the insert return no rows once the product already has the maximum.
func AddProductImage(ctx context.Context, pool *pgxpool.Pool, productID, key string) (*models.ProductImage, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		INSERT INTO product_images (product_id, object_key, position)
		SELECT $1::uuid, $2::text, COALESCE(MAX(position) + 1, 0)
		FROM product_images
		WHERE product_id = $1::uuid
		HAVING COUNT(*) < $3::int
		RETURNING ` + imageColumns

	rows, err := pool.Query(ctx, query, productID, key, MaxImagesPerProduct)
	if err != nil {
		return nil, mapImageErr(err)
	}

	image, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.ProductImage])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrImageLimit
		}
		return nil, mapImageErr(err)
	}

	return &image, nil
}

func mapImageErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrImageExists
		case "23503":
			return ErrNotFound // product deleted in the meantime
		}
	}

	return mapProductErr(err)
}

func ListProductImages(ctx context.Context, pool *pgxpool.Pool, productID string) ([]models.ProductImage, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `SELECT ` + imageColumns + ` FROM product_images WHERE product_id = $1 ORDER BY position, created_at`

	rows, err := pool.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}

	images, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.ProductImage])
	if err != nil {
		return nil, err
	}

	if images == nil {
		images = []models.ProductImage{}
	}

	return images, nil
}

// DeleteProductImage removes the row and returns its object key so the caller can delete the file.
func DeleteProductImage(ctx context.Context, pool *pgxpool.Pool, id, productID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	var key string

	err := pool.QueryRow(ctx,
		`DELETE FROM product_images WHERE id = $1 AND product_id = $2 RETURNING object_key`,
		id, productID,
	).Scan(&key)
	if err != nil {
		return "", mapProductErr(err)
	}

	return key, nil
}

func ListImageKeys(ctx context.Context, pool *pgxpool.Pool, productID string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	rows, err := pool.Query(ctx, `SELECT object_key FROM product_images WHERE product_id = $1`, productID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[string])
}
