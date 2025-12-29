package handler

// @title Nuclear_Rocket_Engine
// @version 1.0
// @description Bmstu Open IT Platform
// @host localhost:8080
// @BasePath /api

import (
	_ "Nuclear_Rocket_Engine/docs"
	"Nuclear_Rocket_Engine/internal/app/config"
	"Nuclear_Rocket_Engine/internal/app/redis"
	"Nuclear_Rocket_Engine/internal/app/repository"
	"path/filepath"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	Repository *repository.Repository
	Redis      *redis.Client
	Config     *config.Config
}

func NewHandler(r *repository.Repository, redisClient *redis.Client, cfg *config.Config) *Handler {
	return &Handler{
		Repository: r,
		Redis:      redisClient,
		Config:     cfg,
	}
}

// GetCurrentUserID получает ID пользователя из контекста
func (h *Handler) GetCurrentUserID(ctx *gin.Context) uint {
	userID, exists := ctx.Get("userID")
	if !exists {
		return 0
	}
	return userID.(uint)
}

// GetCurrentUserIsModerator получает статус модератора из контекста
func (h *Handler) GetCurrentUserIsModerator(ctx *gin.Context) bool {
	isModerator, exists := ctx.Get("isModerator")
	if !exists {
		return false
	}
	return isModerator.(bool)
}

func (h *Handler) RegisterHandler(r *gin.Engine) {
	// HTML роуты для фронтенда (без аутентификации)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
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
		// Публичные эндпоинты
		api.POST("/users", h.Register)
		api.POST("/auth/login", h.Login)
		api.GET("/gases", h.GetGasesAPI)
		api.GET("/gases/:id", h.GetGasAPI)

		// Защищенные эндпоинты
		protected := api.Group("")
		protected.Use(h.WithAuthCheck())
		{
			// Аутентификация
			protected.POST("/auth/logout", h.Logout)
			protected.GET("/users/:id", h.GetUserData)
			protected.PUT("/users/:id", h.UpdateUserData)

			// Домен газов

			protected.POST("/impulse_calculations/draft/gases/:gas_id", h.AddGasToDraft)

			// Домен расчетов импульса
			protected.GET("/impulse_calculations/cart", h.GetCartBadge)
			protected.GET("/impulse_calculations", h.ListImpulseCalculations)
			protected.GET("/impulse_calculations/:id", h.GetImpulseCalculationAPI)
			protected.PUT("/impulse_calculations/:id", h.UpdateImpulseCalculation)
			protected.PUT("/impulse_calculations/:id/form", h.FormImpulseCalculation)
			protected.DELETE("/impulse_calculations/:id", h.DeleteImpulseCalculationAPI)
			protected.DELETE("/impulse_calculations/:id/gases/:gas_id", h.RemoveGasFromImpulseCalculation)
			protected.PUT("/impulse_calculations/:id/gases/:gas_id", h.UpdateImpulseCalculationGas)
			protected.GET("/impulse_calculation", h.ListImpulseCalculationsLite)
			// Админские эндпоинты (только для модераторов)
			admin := protected.Group("")
			admin.Use(h.WithAuthCheck(true))
			{
				admin.POST("/gases", h.CreateGas)
				admin.PUT("/gases/:id", h.UpdateGas)
				admin.DELETE("/gases/:id", h.DeleteGas)
				admin.POST("/gases/:id/image", h.UploadGasImage)
				admin.PUT("/impulse_calculations/:id/resolve", h.ResolveImpulseCalculation)
			}
		}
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
