package middleware

import (
	"errors"
	"log"
	"net/http"

	"local-market/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RequireSeller must run after AuthMiddleware. It loads the caller's shop
// and stores it under "seller", so later handlers (products, orders) can use it.
func RequireSeller(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID := ctx.GetString("user_id")

		seller, err := repository.GetSellerByUserID(ctx.Request.Context(), pool, userID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "seller account required"})
				return
			}

			log.Printf("require seller: %v", err)
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.Set("seller", seller)
		ctx.Next()
	}
}