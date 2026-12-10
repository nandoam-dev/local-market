package handlers

import (
	"net/http"
	"strconv"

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

func parsePaging(ctx *gin.Context) (limit, offset int, ok bool) {
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 50 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 50"})
		return 0, 0, false
	}

	offset, err = strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
		return 0, 0, false
	}

	return limit, offset, true
}
