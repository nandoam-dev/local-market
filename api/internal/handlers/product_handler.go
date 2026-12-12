package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"local-market/internal/models"
	"local-market/internal/repository"
	"local-market/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductInput struct {
	CategoryID  string `json:"category_id" binding:"required,uuid"`
	Title       string `json:"title" binding:"required,min=3,max=150"`
	Description string `json:"description" binding:"max=5000"`
	Price       int64  `json:"price" binding:"required,min=1"`
	Stock       int    `json:"stock" binding:"min=0"`
	Status      string `json:"status" binding:"omitempty,oneof=active hidden"`
}

func (in ProductInput) params() repository.ProductParams {
	status := in.Status
	if status == "" {
		status = "active"
	}

	return repository.ProductParams{
		CategoryID:  in.CategoryID,
		Title:       strings.TrimSpace(in.Title),
		Description: strings.TrimSpace(in.Description),
		Price:       in.Price,
		Stock:       in.Stock,
		Status:      status,
	}
}

func productErr(ctx *gin.Context, err error, action string) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
	case errors.Is(err, repository.ErrInvalidCategory):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "category does not exist"})
	default:
		log.Printf("%s: %v", action, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// withImageURL fills the cover image URL from the key the query returned.
func withImageURL(store *storage.Storage, v *models.ProductView) {
	if v.ImageKey != nil {
		url := store.PublicURL(*v.ImageKey)
		v.ImageURL = &url
	}
}

// ───────────── Seller routes (behind RequireSeller) ─────────────

func CreateProductHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		var input ProductInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		product, err := repository.CreateProduct(ctx.Request.Context(), pool, seller.ID, input.params())
		if err != nil {
			productErr(ctx, err, "create product")
			return
		}

		ctx.JSON(http.StatusCreated, product)
	}
}

func ListMyProductsHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		limit, offset, ok := parsePaging(ctx)
		if !ok {
			return
		}

		products, err := repository.ListProductsBySeller(ctx.Request.Context(), pool, seller.ID, limit, offset)
		if err != nil {
			productErr(ctx, err, "list my products")
			return
		}

		for i := range products {
			if products[i].ImageKey != nil {
				url := store.PublicURL(*products[i].ImageKey)
				products[i].ImageURL = &url
			}
		}

		ctx.JSON(http.StatusOK, products)
	}
}

type myProductDetail struct {
	models.Product
	Images []imageOut `json:"images"`
}

func GetMyProductHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		product, err := repository.GetProductForSeller(ctx.Request.Context(), pool, ctx.Param("id"), seller.ID)
		if err != nil {
			productErr(ctx, err, "get my product")
			return
		}

		images, err := repository.ListProductImages(ctx.Request.Context(), pool, product.ID)
		if err != nil {
			productErr(ctx, err, "get my product images")
			return
		}

		ctx.JSON(http.StatusOK, myProductDetail{Product: *product, Images: imagesOut(store, images)})
	}
}

func UpdateMyProductHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		var input ProductInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		product, err := repository.UpdateProduct(ctx.Request.Context(), pool, ctx.Param("id"), seller.ID, input.params())
		if err != nil {
			productErr(ctx, err, "update product")
			return
		}

		ctx.JSON(http.StatusOK, product)
	}
}

// DeleteMyProductHandler also removes the product's image files from the bucket.
// The keys are read first because the rows disappear with the product (ON DELETE CASCADE),
// but they are only used after the delete succeeded, so another seller's ID deletes nothing.
func DeleteMyProductHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		keys, err := repository.ListImageKeys(ctx.Request.Context(), pool, ctx.Param("id"))
		if err != nil {
			productErr(ctx, err, "list image keys")
			return
		}

		if err := repository.DeleteProduct(ctx.Request.Context(), pool, ctx.Param("id"), seller.ID); err != nil {
			productErr(ctx, err, "delete product")
			return
		}

		for _, key := range keys {
			if err := store.Delete(ctx.Request.Context(), key); err != nil {
				log.Printf("delete object %s: %v", key, err)
			}
		}

		ctx.JSON(http.StatusOK, gin.H{"message": "product deleted"})
	}
}

// ───────────── Public routes ─────────────

func ListProductsHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		limit, offset, ok := parsePaging(ctx)
		if !ok {
			return
		}

		filter := repository.ProductFilter{
			Category:   strings.TrimSpace(ctx.Query("category")),
			City:       strings.TrimSpace(ctx.Query("city")),
			SellerSlug: strings.TrimSpace(ctx.Query("seller")),
			Query:      strings.TrimSpace(ctx.Query("q")),
			Limit:      limit,
			Offset:     offset,
		}

		products, err := repository.ListActiveProducts(ctx.Request.Context(), pool, filter)
		if err != nil {
			productErr(ctx, err, "list products")
			return
		}

		for i := range products {
			withImageURL(store, &products[i])
		}

		ctx.JSON(http.StatusOK, products)
	}
}

type productDetail struct {
	models.ProductView
	Images []imageOut `json:"images"`
}

func GetProductHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		product, err := repository.GetActiveProduct(ctx.Request.Context(), pool, ctx.Param("id"))
		if err != nil {
			productErr(ctx, err, "get product")
			return
		}

		images, err := repository.ListProductImages(ctx.Request.Context(), pool, product.ID)
		if err != nil {
			productErr(ctx, err, "get product images")
			return
		}

		withImageURL(store, product)

		ctx.JSON(http.StatusOK, productDetail{ProductView: *product, Images: imagesOut(store, images)})
	}
}
