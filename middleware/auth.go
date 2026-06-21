package middleware

import (
	"strings"
	internalerror "todo/internal_error"
	"todo/utils"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		autHeader := ctx.GetHeader("Authorization")

		if autHeader == "" {
			ctx.Error(internalerror.ErrUnauthorized)
			ctx.Abort()
			return
		}
		parts := strings.Split(autHeader, " ")
		if len(parts) != 2 {
			ctx.Error(internalerror.ErrUnauthorized)
			ctx.Abort()
			return
		}
		tokenString := parts[1]
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			ctx.Error(internalerror.ErrUnauthorized)
			ctx.Abort()
			return
		}
		userId, err := utils.ExtractedUserID(claims)
		if err != nil {
			ctx.Error(internalerror.ErrUnauthorized)
			ctx.Abort()
			return
		}
		ctx.Set("user_id", userId)
		ctx.Next()
	}
}
