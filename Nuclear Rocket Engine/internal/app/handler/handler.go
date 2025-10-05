package handler

import (
	"Nuclear_Rocket_Engine/internal/app/repository"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	Repo *repository.Repository
}

func New(repo *repository.Repository) *Handler {
	return &Handler{Repo: repo}
}

type TemplateData struct {
	Gases                    []repository.Gas
	SearchQuery              string
	Gas                      repository.Gas
	ImpulseCalculationID     int
	ImpulseCalculationFields []repository.ImpulseCalculationField
	Count                    int
}

func (h *Handler) GetGases(c *gin.Context) {
	q := strings.TrimSpace(c.Query("searchGases"))

	var gases []repository.Gas
	var err error
	if q == "" {
		gases, err = h.Repo.ListGases()
	} else {
		gases, err = h.Repo.Search_Gas(q)
	}
	if err != nil {
		logrus.Error(err)
	}

	impulse_calculation, _ := h.Repo.ListCartGases(1)

	c.HTML(http.StatusOK, "gases.html", gin.H{
		"data": TemplateData{
			Gases:                    gases,
			SearchQuery:              q,
			ImpulseCalculationID:     1,
			ImpulseCalculationFields: impulse_calculation.Gases,
			Count:                    len(impulse_calculation.Gases),
		},
	})
}

func (h *Handler) GetGasInfo(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid id")
		return
	}
	gas, err := h.Repo.GetGasByID(id)
	if err != nil {
		c.String(http.StatusNotFound, "not found")
		return
	}

	impulse_calculation, _ := h.Repo.ListCartGases(1)

	c.HTML(http.StatusOK, "gas_info.html", gin.H{
		"data": TemplateData{
			Gas:                      gas,
			ImpulseCalculationID:     1,
			ImpulseCalculationFields: impulse_calculation.Gases,
			Count:                    len(impulse_calculation.Gases),
		},
	})
}

func (h *Handler) GetImpulseCalculation(c *gin.Context) {
	ImpulseIDStr := strings.TrimSpace(c.Param("id"))
	if ImpulseIDStr == "" {
		ImpulseIDStr = "1"
	}
	ImpulseID, err := strconv.Atoi(ImpulseIDStr)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid application id")
		return
	}

	impulse_calculation, err := h.Repo.ListCartGases(ImpulseID)
	if err != nil {
		c.String(http.StatusNotFound, "application not found")
		return
	}

	c.HTML(http.StatusOK, "impulse_calculation.html", gin.H{
		"data": TemplateData{
			ImpulseCalculationID:     ImpulseID,
			ImpulseCalculationFields: impulse_calculation.Gases,
			Count:                    len(impulse_calculation.Gases),
		},
	})
}
