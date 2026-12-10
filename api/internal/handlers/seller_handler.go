package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"local-market/internal/models"
	"local-market/internal/repository"
	"local-market/internal/slug"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SellerInput struct {
	ShopName       string `json:"shop_name" binding:"required,min=3,max=100"`
	Bio            string `json:"bio" binding:"max=1000"`
	City           string `json:"city" binding:"required,max=100"`
	Area           string `json:"area" binding:"max=100"`
	Phone          string `json:"phone" binding:"max=30"`
	OffersPickup   bool   `json:"offers_pickup"`
	OffersDelivery bool   `json:"offers_delivery"`
}

func (in SellerInput) params() repository.SellerParams {
	return repository.SellerParams{
		ShopName:       strings.TrimSpace(in.ShopName),
		Bio:            strings.TrimSpace(in.Bio),
		City:           strings.TrimSpace(in.City),
		Area:           strings.TrimSpace(in.Area),
		Phone:          strings.TrimSpace(in.Phone),
		OffersPickup:   in.OffersPickup,
		OffersDelivery: in.OffersDelivery,
	}
}

// validate covers rules the binding tags can't express.
func (in SellerInput) validate() string {
	p := in.params()

	if len(p.ShopName) < 3 || p.City == "" {
		return "shop_name (min 3 characters) and city are required"
	}

	if !p.OffersPickup && !p.OffersDelivery {
		return "offer at least one of pickup or delivery"
	}

	return ""
}

func CreateSellerHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := currentUserID(ctx)
		if !ok {
			return
		}

		var input SellerInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if msg := input.validate(); msg != "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}

		params := input.params()
		params.Slug = slug.Make(params.ShopName)

		if params.Slug == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "shop name must contain letters or numbers"})
			return
		}

		if slug.IsReserved(params.Slug) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "shop name already taken"})
			return
		}

		seller, err := repository.CreateSeller(ctx.Request.Context(), pool, userID, params)
		if err != nil {
			switch {
			case errors.Is(err, repository.ErrSellerExists):
				ctx.JSON(http.StatusConflict, gin.H{"error": "you already have a seller profile"})
			case errors.Is(err, repository.ErrSlugTaken):
				ctx.JSON(http.StatusConflict, gin.H{"error": "shop name already taken"})
			default:
				log.Printf("create seller: %v", err)
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			}
			return
		}

		ctx.JSON(http.StatusCreated, seller)
	}
}

// GetMySellerHandler and UpdateMySellerHandler run behind RequireSeller.
func GetMySellerHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller := ctx.MustGet("seller").(*models.SellerProfile)
		ctx.JSON(http.StatusOK, seller)
	}
}

func UpdateMySellerHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		current := ctx.MustGet("seller").(*models.SellerProfile)

		var input SellerInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if msg := input.validate(); msg != "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}

		seller, err := repository.UpdateSeller(ctx.Request.Context(), pool, current.ID, input.params())
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "seller not found"})
				return
			}
			log.Printf("update seller %s: %v", current.ID, err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, seller)
	}
}

func GetSellerBySlugHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		seller, err := repository.GetSellerBySlug(ctx.Request.Context(), pool, ctx.Param("slug"))
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "shop not found"})
				return
			}
			log.Printf("get seller by slug: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, seller)
	}
}

func ListSellersHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		city := strings.TrimSpace(ctx.Query("city"))

		limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
		if err != nil || limit < 1 || limit > 50 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 50"})
			return
		}

		offset, err := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
		if err != nil || offset < 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}

		sellers, err := repository.ListSellers(ctx.Request.Context(), pool, city, limit, offset)
		if err != nil {
			log.Printf("list sellers: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, sellers)
	}
}
