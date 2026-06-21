package middleware

import (
	"net/http"
	internalerror "todo/internal_error"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err

		appErr, ok := err.(*internalerror.AppError)
		if ok {
			c.JSON(
				appErr.Status,
				gin.H{
					"success": false,
					"code":    appErr.Code,
					"message": appErr.Message,
				},
			)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "internal server error",
		})
	}
}
