package handler

import (
	"net/http"

	"github.com/ShekleinAleksey/configuration-service/internal/service"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	ConfigHandler *ConfigHandler
	DeviceHandler *DeviceHandler
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		ConfigHandler: NewConfigHandler(s.ConfigService),
		DeviceHandler: NewDeviceHandler(s.DeviceService),
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	api := router.Group("/api/v1")
	{
		devices := api.Group("/device")
		{
			devices.POST("", h.DeviceHandler.CreateDevice)
			devices.GET("", h.DeviceHandler.GetDevices)
			devices.POST("/:id/configs", h.ConfigHandler.CreateConfig)
			devices.GET("/:id/configs", h.ConfigHandler.GetConfigs)
		}
		configs := api.Group("/configs")
		{
			configs.POST("/:id/apply", h.ConfigHandler.MarkAsApplied)
		}
	}

	return router
}
