package handler

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func (h *Handler) WithAuthCheck(requireModerator ...bool) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		jwtStr := ctx.GetHeader("Authorization")
		if !strings.HasPrefix(jwtStr, jwtPrefix) {
			ctx.AbortWithStatus(http.StatusForbidden)
			return
		}

		// Отрезаем префикс
		jwtStr = jwtStr[len(jwtPrefix):]

		// Проверяем в blacklist перед валидацией JWT
		err := h.Redis.CheckJWTInBlacklist(ctx.Request.Context(), jwtStr)
		if err == nil {
			log.Println("Token found in blacklist - access denied")
			ctx.AbortWithStatus(http.StatusForbidden)
			return
		}

		// Затем проверяем валидность JWT
		token, err := jwt.ParseWithClaims(jwtStr, &ds.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(h.Config.JWT.Token), nil
		})
		if err != nil {
			log.Printf("JWT validation error: %v", err)
			ctx.AbortWithStatus(http.StatusForbidden)
			return
		}

		myClaims := token.Claims.(*ds.JWTClaims)

		// Проверка прав модератора если требуется
		if len(requireModerator) > 0 && requireModerator[0] {
			if !myClaims.IsModerator {
				log.Printf("Access denied: user is not moderator")
				ctx.AbortWithStatus(http.StatusForbidden)
				return
			}
		}

		// Сохраняем данные пользователя в контекст
		ctx.Set("userID", myClaims.UserID)
		ctx.Set("isModerator", myClaims.IsModerator)

		ctx.Next()
	}
}