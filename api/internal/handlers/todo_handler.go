package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"local-market/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func currentUserID(ctx *gin.Context) (string, bool) {
	userID := ctx.GetString("user_id")

	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return "", false
	}

	return userID, true
}

type CreateTodoInput struct {
	Title     string `json:"title" binding:"required,max=255"`
	Completed bool   `json:"completed"`
}

func CreateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := currentUserID(ctx)
		if !ok {
			return
		}

		var input CreateTodoInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		todo, err := repository.CreateTodo(ctx.Request.Context(), pool, input.Title, input.Completed, userID)
		if err != nil {
			log.Printf("create todo: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusCreated, todo)
	}
}

func GetAllTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := currentUserID(ctx)
		if !ok {
			return
		}

		todos, err := repository.GetAllTodos(ctx.Request.Context(), pool, userID)
		if err != nil {
			log.Printf("get all todos: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, todos)
	}
}

func GetTodoByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := currentUserID(ctx)
		if !ok {
			return
		}

		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id < 1 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		todo, err := repository.GetTodoByID(ctx.Request.Context(), pool, id, userID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
				return
			}
			log.Printf("get todo %d: %v", id, err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, todo)
	}
}

type UpdateTodoInput struct {
	Title     string `json:"title" binding:"required,max=255"`
	Completed *bool  `json:"completed" binding:"required"`
}

func UpdateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := currentUserID(ctx)
		if !ok {
			return
		}

		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id < 1 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		var input UpdateTodoInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		todo, err := repository.UpdateTodo(ctx.Request.Context(), pool, id, input.Title, *input.Completed, userID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
				return
			}
			log.Printf("update todo %d: %v", id, err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, todo)
	}
}

func DeleteTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := currentUserID(ctx)
		if !ok {
			return
		}

		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id < 1 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		if err := repository.DeleteTodo(ctx.Request.Context(), pool, id, userID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
				return
			}
			log.Printf("delete todo %d: %v", id, err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"message": "todo deleted"})
	}
}
