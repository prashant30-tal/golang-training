package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"device-store/catalogue-service/internal/catalogue"

	"github.com/gin-gonic/gin"
)

func NewRouter(db *sql.DB, logger *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Recovery wraps the other middleware and handlers.
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	repository := catalogue.NewRepository(db)
	service := catalogue.NewService(repository)
	handler := catalogue.NewHandler(service, logger)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "UP",
			"service": "catalogue-service",
		})
	})

	api := router.Group("/api/v1")
	{
		api.POST("/products", handler.CreateProduct)
		api.GET("/products", handler.ListProducts)
		api.GET("/products/:id", handler.GetProduct)
		api.POST("/products/:id/skus", handler.AddSKU)
		api.GET("/skus/:id", handler.GetSKU)
	}

	return router
}
