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

// @Summary Получить список газов с фильтрацией
// @Description Возвращает список газов с возможностью фильтрации по названию
// @Tags Газы
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param title query string false "Фильтр по названию газа"
// @Success 200 {object} ds.PaginatedResponse "Список газов"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /gases [get]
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

// @Summary Получить информацию о газе
// @Description Возвращает детальную информацию о конкретном газе
// @Tags Газы
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID газа"
// @Success 200 {object} ds.GasDTO "Информация о газе"
// @Failure 400 {object} object "Неверный ID"
// @Failure 404 {object} object "Газ не найден"
// @Router /gases/{id} [get]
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

// @Summary Создать новый газ
// @Description Добавляет новый газ в систему (без изображения)
// @Tags Газы
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param gas body ds.GasCreateRequest true "Данные газа"
// @Success 201 {object} ds.GasDTO "Созданный газ"
// @Failure 400 {object} object "Неверные данные"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /gases [post]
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

	molarMass := float32(1.0) // дефолтное значение
	if req.MolarMass != nil {
		molarMass = *req.MolarMass
	}

	gas := ds.Gas{
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    imageURL,
		MolarMass:   molarMass, // теперь передается с фронта
	}

	if err := h.Repository.CreateGas(&gas); err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	imageURLPtr := &gas.ImageURL
	if gas.ImageURL == "" {
		imageURLPtr = nil
	}

	molarMassPtr := &gas.MolarMass

	gasDTO := ds.GasDTO{
		ID:          gas.ID,
		Title:       gas.Title,
		Description: gas.Description,
		ImageURL:    imageURLPtr,
		MolarMass:   molarMassPtr, // добавляем в DTO
	}

	ctx.JSON(http.StatusCreated, gasDTO)
}

// @Summary Обновить информацию о газе
// @Description Изменяет информацию о существующем газе
// @Tags Газы
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID газа"
// @Param gas body ds.GasUpdateRequest true "Обновленные данные газа"
// @Success 200 {object} ds.GasDTO "Обновленный газ"
// @Failure 400 {object} object "Неверные данные"
// @Failure 404 {object} object "Газ не найден"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /gases/{id} [put]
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

// @Summary Удалить газ
// @Description Удаляет газ из системы вместе с его изображением
// @Tags Газы
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID газа"
// @Success 204 {object} object "Газ удален"
// @Failure 400 {object} object "Неверный ID"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /gases/{id} [delete]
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

// @Summary Добавить изображение для газа
// @Description Загружает изображение для газа, заменяя существующее
// @Tags Газы
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID газа"
// @Param file formData file true "Файл изображения"
// @Success 200 {object} object "URL загруженного изображения"
// @Failure 400 {object} object "Неверный файл или ID"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /gases/{id}/image [post]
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

// @Summary Добавить газ в заявку-черновик
// @Description Добавляет газ в черновик расчета импульса пользователя
// @Tags Расчеты импульса
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param gas_id path int true "ID газа"
// @Success 201 {object} object "Газ добавлен в черновик"
// @Failure 400 {object} object "Неверный ID газа"
// @Failure 500 {object} object "Внутренняя ошибка сервера"
// @Router /impulse_calculations/draft/gases/{gas_id} [post]
func (h *Handler) AddGasToDraft(ctx *gin.Context) {
	gasID, err := strconv.Atoi(ctx.Param("gas_id"))
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	userID := h.GetCurrentUserID(ctx)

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
