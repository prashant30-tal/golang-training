package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"device-store/customer-service/internal/auth"
	"device-store/customer-service/internal/customer"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	db *sql.DB,
	logger *slog.Logger,
	tokens *auth.TokenService,
) http.Handler {

	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Global middleware.
	router.Use(gin.Logger())
	router.Use(RecoveryMiddleware(logger))

	// Dependency creation.
	repository := customer.NewRepository(db)
	service := customer.NewService(repository)
	handler := customer.NewHandler(
		service,
		tokens,
		logger,
	)

	// Health endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "UP",
			"service": "customer-service",
		})
	})

	api := router.Group("/api/v1")

	// Public authentication routes.
	authRoutes := api.Group("/auth")
	authRoutes.POST("/register", handler.Register)
	authRoutes.POST("/login", handler.Login)

	// Protected customer routes.
	customerRoutes := api.Group("/customers")
	customerRoutes.Use(customer.AuthMiddleware(tokens))
	customerRoutes.GET("/me", handler.Me)

	return router
}
