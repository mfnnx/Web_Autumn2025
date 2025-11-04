package handler

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

const jwtPrefix = "Bearer "

type loginReq struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type loginResp struct {
	ExpiresIn   time.Duration `json:"expires_in"`
	AccessToken string        `json:"access_token"`
	TokenType   string        `json:"token_type"`
	UserID      uint          `json:"user_id"`
	IsModerator bool          `json:"is_moderator"`
}

// @Summary Аутентификация пользователя
// @Description Выполняет вход пользователя в систему и возвращает JWT токен
// @Tags Аутентификация
// @Accept json
// @Produce json
// @Param login body ds.LoginRequest true "Данные для входа"
// @Success 200 {object} ds.LoginResponse "Успешная аутентификация"
// @Failure 400 {object} object "Неверный формат запроса"
// @Failure 401 {object} object "Неверные учетные данные"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /auth/login [post]
func (h *Handler) Login(ctx *gin.Context) {
	cfg := h.Config
	req := &loginReq{}

	err := json.NewDecoder(ctx.Request.Body).Decode(req)
	if err != nil {
		ctx.AbortWithError(http.StatusBadRequest, err)
		return
	}

	// Валидация входных данных
	if req.Login == "" || req.Password == "" {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": "login and password are required",
		})
		return
	}

	// Ищем пользователя в базе данных
	user, err := h.Repository.GetUserByUsername(req.Login)
	if err != nil {
		// Для безопасности возвращаем одинаковую ошибку при неверном логине или пароле
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "invalid credentials",
		})
		return
	}

	// Проверяем пароль
	if !checkPasswordHash(req.Password, user.HashedPassword) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "invalid credentials",
		})
		return
	}

	// Генерируем JWT токен с данными пользователя из БД
	token := jwt.NewWithClaims(cfg.JWT.SigningMethod, &ds.JWTClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(cfg.JWT.ExpiresIn).Unix(),
			IssuedAt:  time.Now().Unix(),
			Issuer:    "nuclear-rocket-engine",
		},
		UserID:      user.ID,
		IsModerator: user.IsModerator,
	})

	if token == nil {
		ctx.AbortWithError(http.StatusInternalServerError, fmt.Errorf("token is nil"))
		return
	}

	strToken, err := token.SignedString([]byte(cfg.JWT.Token))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, fmt.Errorf("cant create str token: %w", err))
		return
	}

	ctx.JSON(http.StatusOK, loginResp{
		ExpiresIn:   cfg.JWT.ExpiresIn,
		AccessToken: strToken,
		TokenType:   "Bearer",
		UserID:      user.ID,
		IsModerator: user.IsModerator,
	})
}

// @Summary Выход из системы
// @Description Выполняет выход пользователя и добавляет токен в черный список
// @Tags Аутентификация
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Authorization header string true "Bearer {token}"
// @Success 200 {object} object "Успешный выход"
// @Failure 400 {object} object "Неверный токен"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /auth/logout [post]
func (h *Handler) Logout(ctx *gin.Context) {
	// Получаем заголовок
	jwtStr := ctx.GetHeader("Authorization")
	if !strings.HasPrefix(jwtStr, jwtPrefix) {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": "authorization header is required with Bearer prefix",
		})
		return
	}

	// Отрезаем префикс
	jwtStr = jwtStr[len(jwtPrefix):]

	// Парсим токен чтобы получить expiration time
	token, err := jwt.ParseWithClaims(jwtStr, &ds.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(h.Config.JWT.Token), nil
	})
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": "invalid token",
		})
		return
	}

	claims, ok := token.Claims.(*ds.JWTClaims)
	if !ok {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": "invalid token claims",
		})
		return
	}

	// Вычисляем оставшееся время жизни токена
	expiresAt := time.Unix(claims.ExpiresAt, 0)
	remainingTTL := time.Until(expiresAt)

	if remainingTTL <= 0 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": "token already expired",
		})
		return
	}

	// Сохраняем в блеклист редиса
	err = h.Redis.WriteJWTToBlacklist(ctx.Request.Context(), jwtStr, remainingTTL)
	if err != nil {
		log.Printf("Failed to blacklist token: %v", err)
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	log.Printf("Token blacklisted successfully, TTL: %v", remainingTTL)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "successfully logged out",
	})
}

// checkPasswordHash проверяет соответствие пароля и хэша
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
