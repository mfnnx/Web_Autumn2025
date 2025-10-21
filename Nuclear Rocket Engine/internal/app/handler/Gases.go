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

// 1. GET /api/gases - список газов с фильтрацией
func (h *Handler) GetGasesAPI(ctx *gin.Context) {
	title := ctx.Query("title")

	gases, total, err := h.Repository.GetGasesFiltered(title)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	var gasDTOs []ds.GasDTO
	for _, gas := range gases {
		imageURL := &gas.ImageURL
		if gas.ImageURL == "" {
			imageURL = nil
		}
		gasDTOs = append(gasDTOs, ds.GasDTO{
			ID:          gas.ID,
			Title:       gas.Title,
			Description: gas.Description,
			ImageURL:    imageURL,
		})
	}

	ctx.JSON(http.StatusOK, ds.PaginatedResponse{
		Items: gasDTOs,
		Total: total,
	})
}

// 2. GET /api/gases/:id - одна запись
func (h *Handler) GetGasAPI(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	gas, err := h.Repository.GetGasByID(uint32(id))
	if err != nil {
		h.errorHandler(ctx, http.StatusNotFound, err)
		return
	}

	imageURL := &gas.ImageURL
	if gas.ImageURL == "" {
		imageURL = nil
	}

	gasDTO := ds.GasDTO{
		ID:          gas.ID,
		Title:       gas.Title,
		Description: gas.Description,
		ImageURL:    imageURL,
	}

	ctx.JSON(http.StatusOK, gasDTO)
}

// 3. POST /api/gases - добавление (без изображения)
func (h *Handler) CreateGas(ctx *gin.Context) {
	var req ds.GasCreateRequest
	if err := ctx.BindJSON(&req); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	imageURL := ""
	if req.ImageURL != nil {
		imageURL = *req.ImageURL
	}

	gas := ds.Gas{
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    imageURL,
	}

	if err := h.Repository.CreateGas(&gas); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	imageURLPtr := &gas.ImageURL
	if gas.ImageURL == "" {
		imageURLPtr = nil
	}

	gasDTO := ds.GasDTO{
		ID:          gas.ID,
		Title:       gas.Title,
		Description: gas.Description,
		ImageURL:    imageURLPtr,
	}

	ctx.JSON(http.StatusCreated, gasDTO)
}

// 4. PUT /api/gases/:id - изменение
func (h *Handler) UpdateGas(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	var req ds.GasUpdateRequest
	if err := ctx.BindJSON(&req); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	gas, err := h.Repository.UpdateGas(uint32(id), req)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	imageURL := &gas.ImageURL
	if gas.ImageURL == "" {
		imageURL = nil
	}

	gasDTO := ds.GasDTO{
		ID:          gas.ID,
		Title:       gas.Title,
		Description: gas.Description,
		ImageURL:    imageURL,
	}

	ctx.JSON(http.StatusOK, gasDTO)
}

// 5. DELETE /api/gases/:id - удаление
func (h *Handler) DeleteGas(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.DeleteGas(uint32(id)); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusNoContent, gin.H{
		"message": "Газ удален",
	})
}

// 6. POST /api/gases/:id/image - добавление изображения
func (h *Handler) UploadGasImage(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	file, err := ctx.FormFile("file")
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	imageURL, err := h.Repository.UploadGasImage(uint32(id), file)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"image_url": imageURL})
}

// 7. POST /api/impulse_calculations/draft/gases/:gas_id - добавление в заявку-черновик
func (h *Handler) AddGasToDraft(ctx *gin.Context) {
	gasID, err := strconv.Atoi(ctx.Param("gas_id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	userID := h.GetCurrentUserID()

	calc, err := h.Repository.CreateOrGetImpulseCalculation(userID)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	if err := h.Repository.AddGasToCalculation(calc.ID, uint32(gasID), 1); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message":        "Газ добавлен в черновик расчета",
		"calculation_id": calc.ID,
	})
}
