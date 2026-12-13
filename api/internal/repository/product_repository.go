package repository

import (
	"context"
	"errors"

	"local-market/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidCategory = errors.New("category does not exist")

const productColumns = `id, seller_id, category_id, title, description, price, stock, status, created_at, updated_at`

const productViewSelect = `
	SELECT p.id, p.seller_id, p.category_id, p.title, p.description, p.price, p.stock,
	       p.status, p.created_at, p.updated_at,
	       json_build_object('id', c.id, 'name', c.name, 'slug', c.slug) AS category,
	       s.shop_name, s.slug AS shop_slug, s.city,
	       (SELECT object_key FROM product_images
	        WHERE product_id = p.id
	        ORDER BY position, created_at LIMIT 1) AS image_key
	FROM products p
	JOIN seller_profiles s ON s.id = p.seller_id
	JOIN categories c ON c.id = p.category_id
`

type ProductParams struct {
	CategoryID  string
	Title       string
	Description string
	Price       int64
	Stock       int
	Status      string
}

type ProductFilter struct {
	Category   string // category slug
	City       string
	SellerSlug string
	Query      string
	Limit      int
	Offset     int
}

// mapProductErr turns Postgres errors into repository errors.
func mapProductErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "22P02": // malformed UUID in the URL
			return ErrNotFound
		case "23503": // foreign key violation: unknown category_id
			return ErrInvalidCategory
		}
	}

	return err
}

func CreateProduct(ctx context.Context, pool *pgxpool.Pool, sellerID string, p ProductParams) (*models.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		INSERT INTO products (seller_id, category_id, title, description, price, stock, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING ` + productColumns

	rows, err := pool.Query(ctx, query, sellerID, p.CategoryID, p.Title, p.Description, p.Price, p.Stock, p.Status)
	if err != nil {
		return nil, mapProductErr(err)
	}

	product, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Product])
	if err != nil {
		return nil, mapProductErr(err)
	}

	return &product, nil
}

// GetProductForSeller returns any status, but only if the seller owns it.
func GetProductForSeller(ctx context.Context, pool *pgxpool.Pool, id, sellerID string) (*models.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `SELECT ` + productColumns + ` FROM products WHERE id = $1 AND seller_id = $2`

	rows, err := pool.Query(ctx, query, id, sellerID)
	if err != nil {
		return nil, mapProductErr(err)
	}

	product, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Product])
	if err != nil {
		return nil, mapProductErr(err)
	}

	return &product, nil
}

func ListProductsBySeller(ctx context.Context, pool *pgxpool.Pool, sellerID string, limit, offset int) ([]models.ProductListItem, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		SELECT p.id, p.seller_id, p.category_id, p.title, p.description, p.price, p.stock,
		       p.status, p.created_at, p.updated_at,
		       json_build_object('id', c.id, 'name', c.name, 'slug', c.slug) AS category,
		       (SELECT object_key FROM product_images
		        WHERE product_id = p.id
		        ORDER BY position, created_at LIMIT 1) AS image_key
		FROM products p
		JOIN categories c ON c.id = p.category_id
		WHERE p.seller_id = $1
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := pool.Query(ctx, query, sellerID, limit, offset)
	if err != nil {
		return nil, err
	}

	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.ProductListItem])
	if err != nil {
		return nil, err
	}

	if products == nil {
		products = []models.ProductListItem{}
	}

	return products, nil
}

func UpdateProduct(ctx context.Context, pool *pgxpool.Pool, id, sellerID string, p ProductParams) (*models.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		UPDATE products
		SET category_id = $1, title = $2, description = $3, price = $4, stock = $5,
		    status = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7 AND seller_id = $8
		RETURNING ` + productColumns

	rows, err := pool.Query(ctx, query, p.CategoryID, p.Title, p.Description, p.Price, p.Stock, p.Status, id, sellerID)
	if err != nil {
		return nil, mapProductErr(err)
	}

	product, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Product])
	if err != nil {
		return nil, mapProductErr(err)
	}

	return &product, nil
}

func DeleteProduct(ctx context.Context, pool *pgxpool.Pool, id, sellerID string) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	tag, err := pool.Exec(ctx, `DELETE FROM products WHERE id = $1 AND seller_id = $2`, id, sellerID)
	if err != nil {
		return mapProductErr(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// GetActiveProduct is the public single-product lookup.
func GetActiveProduct(ctx context.Context, pool *pgxpool.Pool, id string) (*models.ProductView, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	rows, err := pool.Query(ctx, productViewSelect+` WHERE p.id = $1 AND p.status = 'active'`, id)
	if err != nil {
		return nil, mapProductErr(err)
	}

	product, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.ProductView])
	if err != nil {
		return nil, mapProductErr(err)
	}

	return &product, nil
}

// ListActiveProducts is the public browse/search query. Empty filters are ignored.
func ListActiveProducts(ctx context.Context, pool *pgxpool.Pool, f ProductFilter) ([]models.ProductView, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := productViewSelect + `
		WHERE p.status = 'active'
		  AND ($1::text = '' OR LOWER(s.city) = LOWER($1::text))
		  AND ($2::text = '' OR p.category_id IN (SELECT id FROM categories WHERE slug = $2::text))
		  AND ($3::text = '' OR s.slug = $3::text)
		  AND ($4::text = '' OR p.title ILIKE '%' || $4::text || '%')
		ORDER BY p.created_at DESC
		LIMIT $5 OFFSET $6
	`

	rows, err := pool.Query(ctx, query, f.City, f.Category, f.SellerSlug, f.Query, f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}

	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.ProductView])
	if err != nil {
		return nil, err
	}

	if products == nil {
		products = []models.ProductView{}
	}

	return products, nil
}
