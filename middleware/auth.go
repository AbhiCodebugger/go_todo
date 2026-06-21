package middleware

import (
	"os"
	"strings"
	internalerror "todo/internal_error"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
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
		secret := os.Getenv("JWT_SECRET")
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			ctx.Error(internalerror.ErrUnauthorized)
			ctx.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			ctx.Error(internalerror.ErrUnauthorized)
			ctx.Abort()
			return
		}
		userIdFloat, ok := claims["user_id"].(float64)
		if !ok {
			ctx.Error(internalerror.ErrUnauthorized)
			ctx.Abort()
			return
		}
		userId := uint(userIdFloat)
		ctx.Set("user_id", userId)
		ctx.Next()
	}
}
