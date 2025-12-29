package handler

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const (
	R  = 8.314
	g0 = 9.8
)

func calculateGammaFromMolarMass(MolarMass, temperature float32) float32 {
	gamma := float32(1.67) // для легких газов

	if MolarMass > 0.004 { // тяжелее гелия
		gamma = 1.4
	}

	if MolarMass > 0.028 { // тяжелее азота
		gamma = 1.3
	}
	if MolarMass > 0.044 { // тяжелее CO2
		gamma = 1.25
	}
	if temperature > 2500 {
		// При высоких температурах γ стремится к 1.67 для всех газов
		correction := (1.67 - gamma) * (temperature - 2500) / 5000
		if correction > 0 {
			gamma += correction
			if gamma > 1.67 {
				gamma = 1.67
			}
		}
	}
	return gamma
}

func (h *Handler) recalcImpulse(fields []ds.ImpulseCalculationField, temperature float32) []ds.ImpulseCalculationField {
	t := temperature
	if t <= 0 {
		t = 2800
	}

	fmt.Printf("=== DEBUG recalcImpulseForFields ===\n")
	fmt.Printf("Temperature: %f\n", t)
	fmt.Printf("Fields count: %d\n", len(fields))

	for i := range fields {
		fmt.Printf("Field %d: GasID=%d, Mass=%f\n", i, fields[i].GasID, fields[i].Mass)

		gas, err := h.Repository.GetGasByID(fields[i].GasID)
		if err != nil {
			fmt.Printf("  ERROR getting gas %d: %v\n", fields[i].GasID, err)
			gas.MolarMass = 0.002016
		} else {
			fmt.Printf("  Gas: %s, MolarMass=%f\n", gas.Title, gas.MolarMass)
		}

		if gas.MolarMass <= 0 {
			fmt.Printf("  WARNING: zero molar mass, using hydrogen default\n")
			gas.MolarMass = 0.002016
		}

		gamma := calculateGammaFromMolarMass(gas.MolarMass, temperature)
		fmt.Printf("  Gamma: %f\n", gamma)

		numerator := 2 * gamma * R * t
		denominator := (gamma - 1) * gas.MolarMass
		fmt.Printf("  Numerator: %f, Denominator: %f\n", numerator, denominator)

		if denominator <= 0 {
			fmt.Printf("  ERROR: denominator is zero or negative!\n")
			denominator = 0.0001
		}

		exhaustVelocity := math.Sqrt(float64(numerator / denominator))
		specificImpulse := exhaustVelocity / g0

		fmt.Printf("  Exhaust velocity: %f, Specific impulse: %f\n", exhaustVelocity, specificImpulse)

		fields[i].Impulse = float32(specificImpulse * float64(fields[i].Mass) * g0)
		fmt.Printf("  Final impulse: %f\n", fields[i].Impulse)
	}

	fmt.Printf("=== END DEBUG ===\n")
	return fields
}

// GET "/impulse_calculation/:id" — показать расчёт (пересчитав импульс от calc.Temperature)
func (h *Handler) GetImpulseCalculation(ctx *gin.Context) {
	idStr := strings.TrimSpace(ctx.Param("id"))
	var (
		calc ds.ImpulseCalculation
		err  error
	)

	if idStr == "" {
		calc, err = h.Repository.CreateOrGetImpulseCalculation(1)
		if err != nil {
			ctx.Redirect(http.StatusFound, "/gases")
			return
		}
	} else {
		id, convErr := strconv.Atoi(idStr)
		if convErr != nil {
			ctx.Redirect(http.StatusFound, "/gases")
			return
		}
		calc, err = h.Repository.GetImpulseCalculationByID(uint(id))
		if err != nil {
			ctx.Redirect(http.StatusFound, "/gases")
			return
		}
		if calc.Status == string(ds.DELETED) {
			ctx.Redirect(http.StatusFound, "/gases")
			return
		}
		if len(calc.Fields) == 0 {
			ctx.Redirect(http.StatusFound, "/gases")
			return
		}
	}

	// Если пришла температура в query — обновим в заявке
	if rawT := strings.TrimSpace(ctx.Query("temperature")); rawT != "" {
		if f, conv := strconv.ParseFloat(rawT, 32); conv == nil && f > 0 {
			if err := h.Repository.UpdateCalculationTemperature(calc.ID, float32(f)); err == nil {
				calc.Temperature = float32(f)
			}
		}
	}

	// Пересчитать импульс перед отображением
	calc.Fields = h.recalcImpulse(calc.Fields, calc.Temperature)

	ctx.HTML(http.StatusOK, "impulse_calculation.html", gin.H{
		"data": GasesTemplateData{
			ImpulseCalculationID:     uint(calc.ID),
			ImpulseCalculationFields: calc.Fields,
			Count:                    len(calc.Fields),
			Temperature:              calc.Temperature,
		},
	})
}

// POST "/impulse_calculation/add" — добавить строку (mass), температуру держим в заявке
func (h *Handler) AddGasInImpulseCalculation(ctx *gin.Context) {
	rawID := ctx.PostForm("gas_id")
	gasID, err := strconv.Atoi(rawID)
	if err != nil || gasID <= 0 {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	mass := float32(1)
	if s := strings.TrimSpace(ctx.PostForm("mass")); s != "" {
		if f, convErr := strconv.ParseFloat(s, 32); convErr == nil && f > 0 {
			mass = float32(f)
		}
	}

	app, err := h.Repository.CreateOrGetImpulseCalculation(1)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	// Если прислали температуру — обновим у заявки
	if s := strings.TrimSpace(ctx.PostForm("temperature")); s != "" {
		if f, convErr := strconv.ParseFloat(s, 32); convErr == nil && f > 0 {
			if err := h.Repository.UpdateCalculationTemperature(app.ID, float32(f)); err == nil {
				app.Temperature = float32(f)
			}
		}
	}

	if err := h.Repository.AddGasToCalculation(app.ID, uint32(gasID), mass); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Redirect(http.StatusMovedPermanently, "/gases?searchGases="+ctx.PostForm("searchGases"))
}

// POST "/impulse_calculation/delete" — удалить расчёт
func (h *Handler) DeleteImpulseCalculation(ctx *gin.Context) {
	idStr := ctx.PostForm("impulse_calculation_id")
	calcID, err := strconv.Atoi(idStr)
	if err != nil || calcID <= 0 {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	logrus.Warn("delete calculation: ", idStr)

	if err := h.Repository.DeleteImpulseCalculation(uint(calcID)); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.Redirect(http.StatusMovedPermanently, "/gases")
}

// @Summary Получить иконку корзины
// @Description Возвращает информацию о черновике расчета пользователя
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} ds.CartBadgeDTO "Информация о корзине"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /impulse_calculations/cart [get]
func (h *Handler) GetCartBadge(ctx *gin.Context) {
	userID := h.GetCurrentUserID(ctx)
	draft, err := h.Repository.GetDraftCalculation(userID)
	if err != nil {
		ctx.JSON(http.StatusOK, ds.CartBadgeDTO{
			CalculationID: nil,
			Count:         0,
		})
		return
	}

	fullCalculation, err := h.Repository.GetImpulseCalculationWithGases(draft.ID)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, ds.CartBadgeDTO{
		CalculationID: &fullCalculation.ID,
		Count:         len(fullCalculation.Fields),
	})
}

// @Summary Получить список расчетов с фильтрацией
// @Description Возвращает список расчетов импульса с фильтрацией по статусу и дате
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Param authorization header string true "JWT Token in format: Bearer {token}"
// @Param status query string false "Фильтр по статусу"
// @Param from query string false "Начальная дата (YYYY-MM-DD)"
// @Param to query string false "Конечная дата (YYYY-MM-DD)"
// @Success 200 {array} ds.ImpulseCalculationDTO "Список расчетов"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /impulse_calculations [get]
func (h *Handler) ListImpulseCalculations(ctx *gin.Context) {
	// 1. Считываем параметры
	status := ctx.Query("status")
	from := ctx.Query("from")
	to := ctx.Query("to")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))

	// Флаг для теста (использовать индекс или нет)
	useIndex := ctx.DefaultQuery("use_index", "true") != "false"

	// 2. Определяем, кто делает запрос
	currentUserID := h.GetCurrentUserID(ctx)
	isModerator := ctx.GetBool("isModerator")

	fmt.Printf("\n[DEBUG AUTH] Request by UserID=%d. IsModerator=%v\n", currentUserID, isModerator)

	// 3. Определяем ID для фильтрации
	filterUserID := 0

	if isModerator {
		// Модератор может фильтровать по юзеру
		if queryUserID := ctx.Query("user_id"); queryUserID != "" && queryUserID != "all" {
			if id, err := strconv.Atoi(queryUserID); err == nil {
				filterUserID = id
			}
		}
	} else {
		// Обычный юзер видит только свое
		filterUserID = int(currentUserID)
	}

	// 4. Запрос в базу
	// (В репозитории должен быть добавлен .Preload("Fields") !)
	paginatedResult, err := h.Repository.GetImpulseCalculationsFiltered(filterUserID, status, from, to, page, limit, useIndex)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	var userStats []ds.UserStatDTO
	if isModerator {
		stats, err := h.Repository.GetUserStats()
		if err == nil {
			userStats = stats
		} else {
			fmt.Printf("[ERROR] GetUserStats failed: %v\n", err)
			userStats = []ds.UserStatDTO{}
		}
	}

	dbTimeMs := paginatedResult.QueryDuration.Seconds() * 1000.0

	fmt.Printf("[BENCHMARK] Role=%v | FilterUserID=%d | UseIndex=%v | Time=%.2f ms | Total=%d\n",
		isModerator, filterUserID, useIndex, dbTimeMs, paginatedResult.Total,
	)

	// 5. Маппинг данных (DTO)
	calculationDTOs := make([]ds.ImpulseCalculationDTO, 0)

	if paginatedResult.Items != nil {
		for _, calc := range paginatedResult.Items {

			// --- НОВЫЙ БЛОК: Маппинг полей (Fields) ---
			var fieldsDTO []ds.ImpulseCalculationFieldDTO
			for _, f := range calc.Fields {
				fieldsDTO = append(fieldsDTO, ds.ImpulseCalculationFieldDTO{
					ImpulseCalculationID: f.ImpulseCalculationID,
					GasID:                f.GasID,
					Mass:                 f.Mass,
					Impulse:              f.Impulse, // Передаем импульс, чтобы фронт мог посчитать сумму
				})
			}
			// ------------------------------------------

			dto := ds.ImpulseCalculationDTO{
				ID:           calc.ID,
				UserID:       calc.UserID,
				Status:       calc.Status,
				Temperature:  calc.Temperature,
				DateCreated:  calc.DateCreated,
				DateFormed:   &calc.DateFormed,
				DateAccepted: &calc.DateAccepted,
				Fields:       fieldsDTO, // Вставляем список полей в DTO
			}
			calculationDTOs = append(calculationDTOs, dto)
		}
	}

	// 6. Ответ
	ctx.JSON(http.StatusOK, gin.H{
		"items":      calculationDTOs,
		"total":      paginatedResult.Total,
		"time_ms":    dbTimeMs,
		"user_stats": userStats,
	})
}

// @Summary Получить информацию о расчете
// @Description Возвращает детальную информацию о расчете импульса с газами
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID расчета"
// @Success 200 {object} ds.ImpulseCalculationDTO "Информация о расчете"
// @Failure 400 {object} object "Неверный ID"
// @Failure 404 {object} object "Расчет не найден"
// @Router /impulse_calculations/{id} [get]
func (h *Handler) GetImpulseCalculationAPI(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	calculation, err := h.Repository.GetImpulseCalculationWithGases(uint(id))
	if err != nil {
		h.errorHandler(ctx, http.StatusNotFound, err)
		return
	}

	var fields []ds.ImpulseCalculationFieldDTO
	for _, field := range calculation.Fields {
		imageURL := &field.Gas.ImageURL
		if field.Gas.ImageURL == "" {
			imageURL = nil
		}

		fields = append(fields, ds.ImpulseCalculationFieldDTO{
			ImpulseCalculationID: field.ImpulseCalculationID,
			GasID:                field.GasID,
			Mass:                 field.Mass,
			Impulse:              field.Impulse,
			Gas: &ds.GasDTO{
				ID:          field.Gas.ID,
				Title:       field.Gas.Title,
				Description: field.Gas.Description,
				ImageURL:    imageURL,
			},
		})
	}

	calculationDTO := ds.ImpulseCalculationDTO{
		ID:           calculation.ID,
		UserID:       calculation.UserID,
		Status:       calculation.Status,
		Temperature:  calculation.Temperature,
		DateCreated:  calculation.DateCreated,
		DateFormed:   &calculation.DateFormed,
		DateAccepted: &calculation.DateAccepted,
		ModeratorID:  calculation.ModeratorID,
		Fields:       fields,
	}

	if calculation.DateFormed.IsZero() {
		calculationDTO.DateFormed = nil
	}
	if calculation.DateAccepted.IsZero() {
		calculationDTO.DateAccepted = nil
	}

	if calculation.User.ID != 0 {
		calculationDTO.User = &ds.UserDTO{
			ID:          calculation.User.ID,
			Login:       calculation.User.Login,
			IsModerator: calculation.User.IsModerator,
		}
	}
	if calculation.Moderator.ID != 0 {
		calculationDTO.Moderator = &ds.UserDTO{
			ID:          calculation.Moderator.ID,
			Login:       calculation.Moderator.Login,
			IsModerator: calculation.Moderator.IsModerator,
		}
	}

	ctx.JSON(http.StatusOK, calculationDTO)
}

// @Summary Обновить расчет импульса
// @Description Изменяет поля расчета импульса
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID расчета"
// @Param calculation body ds.ImpulseCalculationUpdateRequest true "Обновленные данные расчета"
// @Success 204 {object} object "Расчет обновлен"
// @Failure 400 {object} object "Неверные данные"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /impulse_calculations/{id} [put]
func (h *Handler) UpdateImpulseCalculation(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	var req ds.ImpulseCalculationUpdateRequest
	if err := ctx.BindJSON(&req); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.UpdateImpulseCalculationUserFields(uint(id), req); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusNoContent, gin.H{
		"message": "Данные расчета обновлены",
	})
}

// @Summary Сформировать расчет
// @Description Отмечает расчет как сформированный создателем
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID расчета"
// @Success 204 {object} object "Расчет сформирован"
// @Failure 400 {object} object "Ошибка формирования"
// @Router /impulse_calculations/{id}/form [put]
// handler/handler.go

func (h *Handler) FormImpulseCalculation(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	userID := h.GetCurrentUserID(ctx)

	// 1. Получаем данные
	calc, err := h.Repository.GetImpulseCalculationWithGases(uint(id))
	if err != nil {
		h.errorHandler(ctx, http.StatusNotFound, err)
		return
	}

	if calc.UserID != userID {
		h.errorHandler(ctx, http.StatusForbidden, fmt.Errorf("only creator can form calculation"))
		return
	}

	// 2. Считаем физику (ваша функция recalcImpulse)
	calculatedFields := h.recalcImpulse(calc.Fields, calc.Temperature)

	// 3. Сохраняем результаты в базу (циклом по газам)
	for _, field := range calculatedFields {
		val := field.Impulse
		req := ds.ImpulseCalculationFieldUpdateRequest{Impulse: &val}

		// Пишем в БД новое значение импульса
		if err := h.Repository.UpdateImpulseCalculationGas(calc.ID, field.GasID, req); err != nil {
			h.errorHandler(ctx, http.StatusInternalServerError, err)
			return
		}
	}

	// 4. Меняем статус на FORMED (вызов метода репозитория, который вы скинули)
	if err := h.Repository.FormImpulseCalculation(uint(id), userID); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Calculated & Formed"})
}

// @Summary Завершить/отклонить расчет
// @Description Обрабатывает расчет модератором (завершение или отклонение)
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID расчета"
// @Param calculation body ds.ImpulseCalculationStatusUpdateRequest true "Статус расчета"
// @Success 204 {object} object "Расчет обработан"
// @Failure 400 {object} object "Неверный статус"
// @Failure 403 {object} object "Недостаточно прав"
// @Router /impulse_calculations/{id}/resolve [put]
func (h *Handler) ResolveImpulseCalculation(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	var req ds.ImpulseCalculationStatusUpdateRequest
	if err := ctx.BindJSON(&req); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	moderatorID := h.GetCurrentUserID(ctx)
	if err := h.Repository.ResolveImpulseCalculation(uint(id), moderatorID, req.Status); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusNoContent, gin.H{
		"message": "Расчет обработан модератором",
	})
}

// @Summary Удалить расчет
// @Description Удаляет расчет (логическое удаление)
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID расчета"
// @Success 204 {object} object "Расчет удален"
// @Failure 400 {object} object "Неверный ID"
// @Failure 403 {object} object "Доступ запрещен"
// @Failure 404 {object} object "Расчет не найден"
// @Router /impulse_calculations/{id} [delete]
func (h *Handler) DeleteImpulseCalculationAPI(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	userID := h.GetCurrentUserID(ctx)

	calc, err := h.Repository.GetImpulseCalculationByID(uint(id))
	if err != nil {
		h.errorHandler(ctx, http.StatusNotFound, err)
		return
	}

	if calc.UserID != userID {
		h.errorHandler(ctx, http.StatusForbidden, fmt.Errorf("only creator can delete calculation"))
		return
	}

	if err := h.Repository.LogicallyDeleteImpulseCalculation(uint(id)); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusNoContent, gin.H{
		"message": "Расчет удален",
	})
}

// @Summary Удалить газ из расчета
// @Description Удаляет газ из расчета импульса
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID расчета"
// @Param gas_id path int true "ID газа"
// @Success 204 {object} object "Газ удален из расчета"
// @Failure 400 {object} object "Неверные ID"
// @Router /impulse_calculations/{id}/gases/{gas_id} [delete]
func (h *Handler) RemoveGasFromImpulseCalculation(ctx *gin.Context) {
	calculationID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	gasID, err := strconv.Atoi(ctx.Param("gas_id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.RemoveGasFromImpulseCalculation(uint(calculationID), uint32(gasID)); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusNoContent, gin.H{
		"message": "Газ удален из расчета",
	})
}

// @Summary Обновить газ в расчете
// @Description Изменяет параметры газа в расчете импульса
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID расчета"
// @Param gas_id path int true "ID газа"
// @Param field body ds.ImpulseCalculationFieldUpdateRequest true "Обновленные параметры газа"
// @Success 200 {object} object "Газ обновлен"
// @Failure 400 {object} object "Неверные данные"
// @Router /impulse_calculations/{id}/gases/{gas_id} [put]
func (h *Handler) UpdateImpulseCalculationGas(ctx *gin.Context) {
	calculationID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("invalid calculation ID"))
		return
	}

	gasID, err := strconv.Atoi(ctx.Param("gas_id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("invalid gas ID"))
		return
	}

	var req ds.ImpulseCalculationFieldUpdateRequest
	if err := ctx.BindJSON(&req); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("invalid request data: %v", err))
		return
	}

	if req.Mass == nil && req.Impulse == nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("no fields to update"))
		return
	}

	if err := h.Repository.UpdateImpulseCalculationGas(uint(calculationID), uint32(gasID), req); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("failed to update gas in calculation: %v", err))
		return
	}

	response := gin.H{
		"message":        "Газ в расчете успешно обновлен",
		"calculation_id": calculationID,
		"gas_id":         gasID,
	}

	if req.Mass != nil {
		response["mass"] = *req.Mass
	}
	if req.Impulse != nil {
		response["impulse"] = *req.Impulse
	}

	ctx.JSON(http.StatusOK, response)
}

// В handler/handler.go:
func (h *Handler) ListImpulseCalculationsLite(c *gin.Context) {
	calcs, err := h.Repository.ListImpulseCalculationsLite()
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": calcs,
	})
}
