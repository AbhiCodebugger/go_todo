package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		fmt.Println("Request Started")
		c.Next()
		duration := time.Since(start)

		fmt.Printf(
			"%s %s %v\n",
			c.Request.Method,
			c.Request.URL.Path,
			duration,
		)
	}
}
