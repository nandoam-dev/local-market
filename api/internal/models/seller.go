package models

import "time"

type SellerProfile struct {
	ID             string    `db:"id" json:"id"`
	UserID         string    `db:"user_id" json:"-"`
	ShopName       string    `db:"shop_name" json:"shop_name"`
	Slug           string    `db:"slug" json:"slug"`
	Bio            string    `db:"bio" json:"bio"`
	City           string    `db:"city" json:"city"`
	Area           string    `db:"area" json:"area"`
	Phone          string    `db:"phone" json:"phone"`
	OffersPickup   bool      `db:"offers_pickup" json:"offers_pickup"`
	OffersDelivery bool      `db:"offers_delivery" json:"offers_delivery"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}
