package handlers

import (
	"log"
	"net/http"

	"local-market/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ListCategoriesHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		categories, err := repository.ListCategories(ctx.Request.Context(), pool)
		if err != nil {
			log.Printf("list categories: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, categories)
	}
}
