// internal/app/handler/impulse_Calculation.go
package handler

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const R = 8.314

// Пересчёт Impulse для всех строк по температуре заявки
func recalcImpulse(fields []ds.ImpulseCalculationField, temperature float32) []ds.ImpulseCalculationField {
	t := temperature
	if t <= 0 {
		t = 2800
	}
	rootT := float32(math.Sqrt(float64(t)))
	for i := range fields {
		fields[i].Impulse = float32(R) * fields[i].Mass * rootT
	}
	return fields
}

// GET "/impulse_Calculation/:id" — показать расчёт (пересчитав импульс от calc.Temperature)
func (h *Handler) GetImpulseCalculation(ctx *gin.Context) {
	idStr := strings.TrimSpace(ctx.Param("id"))
	var (
		calc ds.ImpulseCalculation
		err  error
	)

	if idStr == "" {
		calc, err = h.Repository.CreateOrGetImpulseCalculation(1)
	} else {
		id, convErr := strconv.Atoi(idStr)
		if convErr != nil {
			h.errorHandler(ctx, http.StatusBadRequest, convErr)
			return
		}
		calc, err = h.Repository.GetImpulseCalculationByID(uint(id))
	}
	if err != nil {
		h.errorHandler(ctx, http.StatusNotFound, err)
		return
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
	calc.Fields = recalcImpulse(calc.Fields, calc.Temperature)

	ctx.HTML(http.StatusOK, "impulse_calculation.html", gin.H{
		"data": GasesTemplateData{
			ImpulseCalculationID:     uint(calc.ID),
			ImpulseCalculationFields: calc.Fields,
			Count:                    len(calc.Fields),
			Temperature:              calc.Temperature,
		},
	})
}

// POST "/impulse_Calculation/add" — добавить строку (mass), температуру держим в заявке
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

// POST "/impulse_Calculation/delete" — удалить расчёт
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
