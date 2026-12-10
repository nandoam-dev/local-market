package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func currentUserID(ctx *gin.Context) (string, bool) {
	userID := ctx.GetString("user_id")

	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return "", false
	}

	return userID, true
}