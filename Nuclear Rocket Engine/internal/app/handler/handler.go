package handler

import (
	"Nuclear_Rocket_Engine/internal/app/repository"
	"path/filepath"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

type Handler struct {
	Repository *repository.Repository
}

func NewHandler(r *repository.Repository) *Handler {
	return &Handler{r}
}

func (h *Handler) RegisterHandler(r *gin.Engine) {

	r.GET("/", h.GetGases)
	r.GET("/gases", h.GetGases)
	r.GET("/gases/:id", h.GetGasInfo)

	r.GET("/impulse_calculation", h.GetImpulseCalculation)
	r.GET("/impulse_calculation/:id", h.GetImpulseCalculation)

	r.POST("/impulse_calculation/add", h.AddGasInImpulseCalculation)
	r.POST("/impulse_calculation/delete", h.DeleteImpulseCalculation)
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
