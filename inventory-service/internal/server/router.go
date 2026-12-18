package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"device-store/inventory-service/internal/inventory"

	"github.com/gin-gonic/gin"
)

func NewRouter(db *sql.DB, logger *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Recovery middleware catches panics in HTTP request handling.
	router.Use(RecoveryMiddleware(logger))
	router.Use(gin.Logger())

	repository := inventory.NewRepository(db)
	service := inventory.NewService(repository)
	handler := inventory.NewHandler(service, logger)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "UP",
			"service": "inventory-service",
		})
	})

	api := router.Group("/api/v1")
	{
		api.PUT("/inventory/skus/:skuID", handler.SetStock)
		api.GET("/inventory/skus/:skuID", handler.GetStock)
		api.GET("/inventory", handler.ListStock)
	}

	return router
}
