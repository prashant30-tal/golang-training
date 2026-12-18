package inventory

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) SetStock(c *gin.Context) {
	skuID, ok := parseSKUID(c)
	if !ok {
		return
	}

	var req SetStockRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid stock request. Quantity is required.",
		})
		return
	}

	stock, err := h.service.SetStock(
		c.Request.Context(),
		skuID,
		*req.Quantity,
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, stock)
}

func (h *Handler) GetStock(c *gin.Context) {
	skuID, ok := parseSKUID(c)
	if !ok {
		return
	}

	stock, err := h.service.GetStock(
		c.Request.Context(),
		skuID,
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, stock)
}

func (h *Handler) ListStock(c *gin.Context) {
	records, err := h.service.ListStock(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": records,
	})
}

func parseSKUID(c *gin.Context) (uint64, bool) {
	skuID, err := strconv.ParseUint(c.Param("skuID"), 10, 64)

	if err != nil || skuID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid SKU ID",
		})
		return 0, false
	}

	return skuID, true
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})

	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Inventory record not found",
		})

	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{
			"error": "Request timed out",
		})

	case errors.Is(err, context.Canceled):
		c.Abort()

	default:
		h.logger.Error(
			"unexpected inventory service error",
			"error", err,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
	}
}
