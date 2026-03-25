package middleware

import (
	"errors"
	"go-tweets/pkg/jwt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		headerToken := c.Request.Header.Get("Authorization")
		headerToken = strings.TrimSpace(headerToken)
		if headerToken == "" {
			// c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.AbortWithError(http.StatusUnauthorized, errors.New("missing token"))
			return
		}

		userId, userName, err := jwt.ValidateToken(headerToken, secretKey, true)
		if err != nil {
			c.AbortWithError(http.StatusUnauthorized, errors.New("missing token"))
			return
		}
		c.Set("userId", userId)
		c.Set("userName", userName)
		c.Next()
	}
}

func AuthRefreshTokenMiddleware(secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		headerToken := c.Request.Header.Get("Authorization")
		headerToken = strings.TrimSpace(headerToken)
		if headerToken == "" {
			// c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.AbortWithError(http.StatusUnauthorized, errors.New("missing token"))
			return
		}

		userId, userName, err := jwt.ValidateToken(headerToken, secretKey, false)
		if err != nil {
			c.AbortWithError(http.StatusUnauthorized, errors.New("missing token"))
			return
		}
		c.Set("userId", userId)
		c.Set("userName", userName)
		c.Next()
	}
}
