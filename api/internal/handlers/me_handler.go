package handlers

import (
	"errors"
	"log"
	"net/http"

	"local-market/internal/models"
	"local-market/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func MeHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := currentUserID(ctx)
		if !ok {
			return
		}

		user, err := repository.GetUserByID(ctx.Request.Context(), pool, userID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
			log.Printf("me: get user: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		var seller *models.SellerProfile

		seller, err = repository.GetSellerByUserID(ctx.Request.Context(), pool, userID)
		if err != nil {
			if !errors.Is(err, repository.ErrNotFound) {
				log.Printf("me: get seller: %v", err)
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
				return
			}
			seller = nil
		}

		// seller is null for plain buyers; the frontend uses that to show "Open a shop".
		ctx.JSON(http.StatusOK, gin.H{"user": user, "seller": seller})
	}
}
