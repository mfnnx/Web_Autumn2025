package handler

import (
	"Nuclear_Rocket_Engine/internal/app/repository"
	"path/filepath"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

const HardcodedUserID = 1

type Handler struct {
	Repository *repository.Repository
}

func NewHandler(r *repository.Repository) *Handler {
	return &Handler{r}
}

func (h *Handler) GetCurrentUserID() uint {
	return HardcodedUserID
}

func (h *Handler) RegisterHandler(r *gin.Engine) {
	// HTML роуты для фронтенда
	r.GET("/", h.GetGases)
	r.GET("/gases", h.GetGases)
	r.GET("/gases/:id", h.GetGasInfo)

	r.GET("/impulse_calculation", h.GetImpulseCalculation)
	r.GET("/impulse_calculation/:id", h.GetImpulseCalculation)

	r.POST("/impulse_calculation/add", h.AddGasInImpulseCalculation)
	r.POST("/impulse_calculation/delete", h.DeleteImpulseCalculation)

	// API роуты
	api := r.Group("/api")
	{
		// Домен газов (7 методов)
		api.GET("/gases", h.GetGasesAPI)
		api.GET("/gases/:id", h.GetGasAPI)
		api.POST("/gases", h.CreateGas)
		api.PUT("/gases/:id", h.UpdateGas)
		api.DELETE("/gases/:id", h.DeleteGas)
		api.POST("/gases/:id/image", h.UploadGasImage)
		api.POST("/impulse_calculations/draft/gases/:gas_id", h.AddGasToDraft)

		// Домен расчетов импульса (7 методов)
		api.GET("/impulse_calculations/cart", h.GetCartBadge)
		api.GET("/impulse_calculations", h.ListImpulseCalculations)
		api.GET("/impulse_calculations/:id", h.GetImpulseCalculationAPI)
		api.PUT("/impulse_calculations/:id", h.UpdateImpulseCalculation)
		api.PUT("/impulse_calculations/:id/form", h.FormImpulseCalculation)
		api.PUT("/impulse_calculations/:id/resolve", h.ResolveImpulseCalculation)
		api.DELETE("/impulse_calculations/:id", h.DeleteImpulseCalculationAPI)

		// Домен связи расчетов и газов (2 метода)
		api.DELETE("/impulse_calculations/:id/gases/:gas_id", h.RemoveGasFromImpulseCalculation)
		api.PUT("/impulse_calculations/:id/gases/:gas_id", h.UpdateImpulseCalculationGas)

		// Домен пользователей (5 методов)
		api.POST("/users", h.Register)
		api.GET("/users/:id", h.GetUserData)
		api.PUT("/users/:id", h.UpdateUserData)
		api.POST("/auth/login", h.Login)
		api.POST("/auth/logout", h.Logout)
	}
}

func (h *Handler) RegisterStatic(r *gin.Engine, templatesPath string) {
	r.LoadHTMLGlob(filepath.Join(templatesPath, "*.html"))
	r.Static("/static", "./recources")
}

func (h *Handler) errorHandler(ctx *gin.Context, errorCode int, err error) {
	log.Error(err.Error())
	ctx.JSON(errorCode, gin.H{
		"status":      "error",
		"description": err.Error(),
	})
}
