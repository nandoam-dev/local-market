package handlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"local-market/internal/models"
	"local-market/internal/repository"
	"local-market/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxImageSize = 5 << 20 // 5 MB
	presignTTL   = 5 * time.Minute
)

var imageExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type imageOut struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

func imagesOut(store *storage.Storage, images []models.ProductImage) []imageOut {
	out := make([]imageOut, 0, len(images)) // [] instead of null in JSON

	for _, img := range images {
		out = append(out, imageOut{ID: img.ID, URL: store.PublicURL(img.ObjectKey), Position: img.Position})
	}

	return out
}

type PresignInput struct {
	ContentType string `json:"content_type" binding:"required,oneof=image/jpeg image/png image/webp"`
	Size        int64  `json:"size" binding:"required,min=1,max=5242880"`
}

func PresignImageHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		product, err := repository.GetProductForSeller(ctx.Request.Context(), pool, ctx.Param("id"), seller.ID)
		if err != nil {
			productErr(ctx, err, "presign image")
			return
		}

		var input PresignInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		key := fmt.Sprintf("products/%s/%s%s", product.ID, uuid.NewString(), imageExt[input.ContentType])

		url, err := store.PresignPut(ctx.Request.Context(), key, input.ContentType, input.Size, presignTTL)
		if err != nil {
			log.Printf("presign put: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"upload_url": url,
			"method":     "PUT",
			"headers":    gin.H{"Content-Type": input.ContentType},
			"key":        key,
			"expires_in": int(presignTTL.Seconds()),
		})
	}
}

type ConfirmImageInput struct {
	Key string `json:"key" binding:"required,max=255"`
}

func ConfirmImageHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		product, err := repository.GetProductForSeller(ctx.Request.Context(), pool, ctx.Param("id"), seller.ID)
		if err != nil {
			productErr(ctx, err, "confirm image")
			return
		}

		var input ConfirmImageInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// The key must belong to this product, so a seller can't attach someone else's file.
		if !strings.HasPrefix(input.Key, "products/"+product.ID+"/") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid key"})
			return
		}

		size, contentType, err := store.Head(ctx.Request.Context(), input.Key)
		if err != nil {
			if errors.Is(err, storage.ErrObjectNotFound) {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": "file was not uploaded"})
				return
			}
			log.Printf("head object: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		// Don't trust the presign step alone: check what actually landed in the bucket.
		if size > maxImageSize || imageExt[contentType] == "" {
			_ = store.Delete(ctx.Request.Context(), input.Key)
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "file must be a JPEG, PNG or WebP image up to 5 MB"})
			return
		}

		image, err := repository.AddProductImage(ctx.Request.Context(), pool, product.ID, input.Key)
		if err != nil {
			switch {
			case errors.Is(err, repository.ErrImageLimit):
				_ = store.Delete(ctx.Request.Context(), input.Key)
				ctx.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("maximum %d images per product", repository.MaxImagesPerProduct)})
			case errors.Is(err, repository.ErrImageExists):
				ctx.JSON(http.StatusConflict, gin.H{"error": "image already added"})
			default:
				productErr(ctx, err, "add product image")
			}
			return
		}

		ctx.JSON(http.StatusCreated, imagesOut(store, []models.ProductImage{*image})[0])
	}
}

func DeleteImageHandler(pool *pgxpool.Pool, store *storage.Storage) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)

		product, err := repository.GetProductForSeller(ctx.Request.Context(), pool, ctx.Param("id"), seller.ID)
		if err != nil {
			productErr(ctx, err, "delete image")
			return
		}

		key, err := repository.DeleteProductImage(ctx.Request.Context(), pool, ctx.Param("imageId"), product.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "image not found"})
				return
			}
			productErr(ctx, err, "delete image")
			return
		}

		if err := store.Delete(ctx.Request.Context(), key); err != nil {
			log.Printf("delete object %s: %v", key, err) // row is gone; an orphan file is harmless
		}

		ctx.JSON(http.StatusOK, gin.H{"message": "image deleted"})
	}
}