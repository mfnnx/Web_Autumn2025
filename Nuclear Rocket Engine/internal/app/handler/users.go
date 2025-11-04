package handler

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary Получить данные пользователя
// @Description Возвращает информацию о пользователе для личного кабинета
// @Tags Пользователи
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID пользователя"
// @Success 200 {object} ds.UserDTO "Данные пользователя"
// @Failure 400 {object} object "Неверный ID"
// @Failure 404 {object} object "Пользователь не найден"
// @Router /users/{id} [get]
func (h *Handler) GetUserData(ctx *gin.Context) {
	idStr := ctx.Param("id")

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	user, err := h.Repository.GetUserByID(uint(id))
	if err != nil {
		h.errorHandler(ctx, http.StatusNotFound, err)
		return
	}

	userDTO := ds.UserDTO{
		ID:          user.ID,
		Login:       user.Login,
		IsModerator: user.IsModerator,
	}
	ctx.JSON(http.StatusOK, userDTO)
}

// @Summary Обновить данные пользователя
// @Description Изменяет информацию о пользователе (личный кабинет)
// @Tags Пользователи
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID пользователя"
// @Param user body ds.UserUpdateRequest true "Обновленные данные пользователя"
// @Success 204 {object} object "Данные обновлены"
// @Failure 400 {object} object "Неверные данные"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /users/{id} [put]
func (h *Handler) UpdateUserData(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	var req ds.UserUpdateRequest
	if err := ctx.BindJSON(&req); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.UpdateUser(uint(id), req); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusNoContent, gin.H{
		"message": "Данные пользователя обновлены",
	})
}
