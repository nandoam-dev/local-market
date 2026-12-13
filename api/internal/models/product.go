package models

import "time"

type Product struct {
	ID          string    `db:"id" json:"id"`
	SellerID    string    `db:"seller_id" json:"seller_id"`
	CategoryID  string    `db:"category_id" json:"category_id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	Price       int64     `db:"price" json:"price"`
	Stock       int       `db:"stock" json:"stock"`
	Status      string    `db:"status" json:"status"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// ProductView is what buyers see: the product plus its shop.
type ProductView struct {
	Product
	Category Category `db:"category" json:"category"`
	ShopName string   `db:"shop_name" json:"shop_name"`
	ShopSlug string   `db:"shop_slug" json:"shop_slug"`
	City     string   `db:"city" json:"city"`

	ImageKey *string `db:"image_key" json:"-"`
	ImageURL *string `db:"-" json:"image_url"`
}

// ProductListItem is a seller's product with its cover image.
type ProductListItem struct {
	Product
	Category Category `db:"category" json:"category"`

	ImageKey *string `db:"image_key" json:"-"`
	ImageURL *string `db:"-" json:"image_url"`
}