package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"local-market/internal/auth"
	"local-market/internal/config"
	"local-market/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=5,max=72"`
}

func RegisterHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input RegisterInput

		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		name := strings.TrimSpace(input.Name)

		if len(name) < 2 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "name must be at least 2 characters"})
			return
		}

		email := strings.ToLower(strings.TrimSpace(input.Email))

		hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

		if err != nil {
			log.Printf("hash password: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		user, err := repository.CreateUser(ctx.Request.Context(), pool, name, email, string(hash))

		if err != nil {
			if errors.Is(err, repository.ErrEmailTaken) {
				ctx.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
				return
			}

			log.Printf("register user: %v", err)

			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusCreated, user)
	}
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginOutput struct {
	Token string `json:"token"`
}

func LoginHandler(pool *pgxpool.Pool, cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input LoginInput

		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		email := strings.ToLower(strings.TrimSpace(input.Email))

		user, err := repository.GetUserByEmail(ctx.Request.Context(), pool, email)

		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
				return
			}

			log.Printf("get user by email: %v", err)

			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}

		tokenString, err := auth.GenerateToken(user.ID, cfg.JWTSecret)

		if err != nil {
			log.Printf("generate token: %v", err)

			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, LoginOutput{Token: tokenString})
	}
}
