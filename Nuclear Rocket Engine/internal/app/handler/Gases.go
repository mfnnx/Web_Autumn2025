package handler

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

type GasesTemplateData struct {
	Gases                    []ds.Gas
	SearchQuery              string
	Gas                      ds.Gas
	ImpulseCalculationID     uint
	ImpulseCalculationFields []ds.ImpulseCalculationField
	Count                    int
	Temperature              float32
}

// GET "/" и "/gases" — список газов
func (h *Handler) GetGases(ctx *gin.Context) {
	q := strings.TrimSpace(ctx.Query("searchGases"))

	var gases []ds.Gas
	var err error
	if q == "" {
		gases, err = h.Repository.GetGases()
	} else {
		gases, err = h.Repository.SearchGases(q)
	}
	if err != nil {
		log.Error(err)
		gases = []ds.Gas{}
	}

	calc, err := h.Repository.CreateOrGetImpulseCalculation(1)
	if err == nil {
		calc, err = h.Repository.GetImpulseCalculationByID(calc.ID)
	}
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.HTML(http.StatusOK, "gases.html", gin.H{
		"data": GasesTemplateData{
			Gases:                    gases,
			SearchQuery:              q,
			ImpulseCalculationID:     calc.ID,
			ImpulseCalculationFields: calc.Fields,
			Count:                    len(calc.Fields),
		},
	})
}

// GET "/gases/:id" — карточка одного газа
func (h *Handler) GetGasInfo(ctx *gin.Context) {
	idStr := ctx.Param("id")
	raw, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || raw == 0 {
		ctx.String(http.StatusBadRequest, "invalid id")
		return
	}

	g, err := h.Repository.GetGasByID(uint32(raw))
	if err != nil {
		ctx.String(http.StatusNotFound, "not found")
		return
	}

	calc, err := h.Repository.CreateOrGetImpulseCalculation(1)
	if err == nil {
		calc, err = h.Repository.GetImpulseCalculationByID(calc.ID)
	}
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.HTML(http.StatusOK, "gas_info.html", gin.H{
		"data": GasesTemplateData{
			Gas:                      g,
			ImpulseCalculationID:     calc.ID,
			ImpulseCalculationFields: calc.Fields,
			Count:                    len(calc.Fields),
		},
	})
}
