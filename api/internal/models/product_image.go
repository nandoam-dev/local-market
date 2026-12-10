package models

import "time"

type ProductImage struct {
	ID        string    `db:"id"`
	ProductID string    `db:"product_id"`
	ObjectKey string    `db:"object_key"`
	Position  int       `db:"position"`
	CreatedAt time.Time `db:"created_at"`
}