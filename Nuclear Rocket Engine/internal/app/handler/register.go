package handler

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type registerReq struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type registerResp struct {
	Ok bool `json:"ok"`
}

// @Summary Регистрация пользователя
// @Description Создает нового пользователя в системе
// @Tags Пользователи
// @Accept json
// @Produce json
// @Param user body registerReq true "Данные для регистрации"
// @Success 200 {object} registerResp "Успешная регистрация"
// @Failure 400 {object} object "Неверные данные"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /users [post]
func (h *Handler) Register(ctx *gin.Context) {
	req := &registerReq{}

	err := json.NewDecoder(ctx.Request.Body).Decode(req)
	if err != nil {
		ctx.AbortWithError(http.StatusBadRequest, err)
		return
	}

	if req.Password == "" {
		ctx.AbortWithError(http.StatusBadRequest, fmt.Errorf("password is empty"))
		return
	}

	if req.Login == "" {
		ctx.AbortWithError(http.StatusBadRequest, fmt.Errorf("login is empty"))
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	err = h.Repository.CreateUser(&ds.User{
		Login:          req.Login,
		HashedPassword: string(hashedPassword),
		IsModerator:    false,
	})
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, &registerResp{
		Ok: true,
	})
}
