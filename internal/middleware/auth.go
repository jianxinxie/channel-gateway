package middleware

import "github.com/gin-gonic/gin"

func NoopAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
