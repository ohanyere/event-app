package middlewear

import (
	"event-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ValidateRequest(context *gin.Context) {
	token := context.Request.Header.Get("Authorization")

	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized request",
		})
		return
	}

	id, err := utils.VerifyToken(token)

	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized request",
		})
		return
	}
	context.Set("userId", id)
	context.Next()
}
