package repository

import (
	"context"
	"errors"

	"local-market/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSellerExists = errors.New("user already has a seller profile")
	ErrSlugTaken    = errors.New("shop name already taken")
)

const sellerColumns = `id, user_id, shop_name, slug, bio, city, area, phone, offers_pickup, offers_delivery, created_at, updated_at`

type SellerParams struct {
	ShopName       string
	Slug           string
	Bio            string
	City           string
	Area           string
	Phone          string
	OffersPickup   bool
	OffersDelivery bool
}

func CreateSeller(ctx context.Context, pool *pgxpool.Pool, userID string, p SellerParams) (*models.SellerProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		INSERT INTO seller_profiles
			(user_id, shop_name, slug, bio, city, area, phone, offers_pickup, offers_delivery)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING ` + sellerColumns

	rows, err := pool.Query(ctx, query,
		userID, p.ShopName, p.Slug, p.Bio, p.City, p.Area, p.Phone, p.OffersPickup, p.OffersDelivery)
	if err != nil {
		return nil, err
	}

	seller, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.SellerProfile])
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "seller_profiles_user_id_key":
				return nil, ErrSellerExists
			case "seller_profiles_slug_key":
				return nil, ErrSlugTaken
			}
		}
		return nil, err
	}

	return &seller, nil
}

func GetSellerByUserID(ctx context.Context, pool *pgxpool.Pool, userID string) (*models.SellerProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `SELECT ` + sellerColumns + ` FROM seller_profiles WHERE user_id = $1`

	rows, err := pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	seller, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.SellerProfile])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &seller, nil
}

func GetSellerBySlug(ctx context.Context, pool *pgxpool.Pool, slug string) (*models.SellerProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `SELECT ` + sellerColumns + ` FROM seller_profiles WHERE slug = $1`

	rows, err := pool.Query(ctx, query, slug)
	if err != nil {
		return nil, err
	}

	seller, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.SellerProfile])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &seller, nil
}

// ListSellers returns shops newest first. An empty city means "all cities".
func ListSellers(ctx context.Context, pool *pgxpool.Pool, city string, limit, offset int) ([]models.SellerProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		SELECT ` + sellerColumns + `
		FROM seller_profiles
		WHERE ($1::text = '' OR LOWER(city) = LOWER($1::text))
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := pool.Query(ctx, query, city, limit, offset)
	if err != nil {
		return nil, err
	}

	sellers, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.SellerProfile])
	if err != nil {
		return nil, err
	}

	if sellers == nil {
		sellers = []models.SellerProfile{}
	}

	return sellers, nil
}

// UpdateSeller keeps the slug stable so shop URLs never break when a shop is renamed.
func UpdateSeller(ctx context.Context, pool *pgxpool.Pool, id string, p SellerParams) (*models.SellerProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		UPDATE seller_profiles
		SET shop_name = $1, bio = $2, city = $3, area = $4, phone = $5,
		    offers_pickup = $6, offers_delivery = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
		RETURNING ` + sellerColumns

	rows, err := pool.Query(ctx, query,
		p.ShopName, p.Bio, p.City, p.Area, p.Phone, p.OffersPickup, p.OffersDelivery, id)
	if err != nil {
		return nil, err
	}

	seller, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.SellerProfile])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &seller, nil
}
