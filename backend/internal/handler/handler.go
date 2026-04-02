package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/zhashkevych/todo-app/pkg/service"
)

type Handler struct {
	PurchaseHandler *PurchaseHandler
	CategoryHandler *CategoryHandler
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		PurchaseHandler: NewPurchaseHandler(s.PurchaseService),
		CategoryHandler: NewCategoryHandler(s.CategoryService),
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
			devices.GET("", h.CategoryHandler.GetAllCategories)
			devices.POST("", h.CategoryHandler.CreateCategory)
			devices.GET("/:id", h.CategoryHandler.GetCategory)
			devices.PUT("/:id", h.CategoryHandler.UpdateCategory)
			devices.DELETE("/:id", h.CategoryHandler.DeleteCategory)
		}
	}

	return router
}
