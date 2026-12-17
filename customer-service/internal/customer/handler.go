
package customer

import (
    "context"
    "errors"
    "log/slog"
    "net/http"
    "strings"

    "device-store/customer-service/internal/auth"

    "github.com/gin-gonic/gin"
)

const customerIDContextKey = "customerID"

type Handler struct {
    service *Service
    tokens  *auth.TokenService
    logger  *slog.Logger
}

func NewHandler(
    service *Service,
    tokens *auth.TokenService,
    logger *slog.Logger,
) *Handler {
    return &Handler{
        service: service,
        tokens:  tokens,
        logger:  logger,
    }
}

func (h *Handler) Register(c *gin.Context) {
    var req RegisterRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid registration request",
        })
        return
    }

    customer, err := h.service.Register(
        c.Request.Context(),
        req,
    )

    if err != nil {
        h.writeServiceError(c, err)
        return
    }

    c.JSON(http.StatusCreated, ToResponse(customer))
}

func (h *Handler) Login(c *gin.Context) {
    var req LoginRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid login request",
        })
        return
    }

    customer, err := h.service.Authenticate(
        c.Request.Context(),
        req,
    )

    if err != nil {
        h.writeServiceError(c, err)
        return
    }

    token, err := h.tokens.Generate(customer.ID)
    if err != nil {
        h.logger.Error("generate access token", "error", err)

        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Internal Server Error",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "access_token": token,
        "token_type":   "Bearer",
        "expires_in":   86400,
    })
}

func (h *Handler) Me(c *gin.Context) {
    value, exists := c.Get(customerIDContextKey)

    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Unauthorized",
        })
        return
    }

    customerID, ok := value.(uint64)
    if !ok || customerID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Unauthorized",
        })
        return
    }

    customer, err := h.service.GetByID(
        c.Request.Context(),
        customerID,
    )

    if err != nil {
        h.writeServiceError(c, err)
        return
    }

    c.JSON(http.StatusOK, ToResponse(customer))
}

func (h *Handler) writeServiceError(
    c *gin.Context,
    err error,
) {
    switch {
    case errors.Is(err, ErrInvalidInput):
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid customer details",
        })

    case errors.Is(err, ErrDuplicateEmail):
        c.JSON(http.StatusConflict, gin.H{
            "error": "Email already registered",
        })

    case errors.Is(err, ErrInvalidCredentials):
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Invalid email or password",
        })

    case errors.Is(err, ErrNotFound):
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Customer not found",
        })

    case errors.Is(err, context.DeadlineExceeded):
        c.JSON(http.StatusGatewayTimeout, gin.H{
            "error": "Request timed out",
        })

    case errors.Is(err, context.Canceled):
        // The client may have disconnected.
        c.Abort()

    default:
        h.logger.Error("customer request failed", "error", err)

        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Internal Server Error",
        })
    }
}

// AuthMiddleware validates the Bearer token and stores
// the authenticated customer's ID in Gin's context.
func AuthMiddleware(tokens *auth.TokenService) gin.HandlerFunc {
    return func(c *gin.Context) {
        parts := strings.Fields(
            c.GetHeader("Authorization"),
        )

        if len(parts) != 2 ||
            !strings.EqualFold(parts[0], "Bearer") {
            c.AbortWithStatusJSON(
                http.StatusUnauthorized,
                gin.H{"error": "Missing bearer token"},
            )
            return
        }

        claims, err := tokens.Parse(parts[1])
        if err != nil {
            c.AbortWithStatusJSON(
                http.StatusUnauthorized,
                gin.H{"error": "Invalid or expired token"},
            )
            return
        }

        c.Set(customerIDContextKey, claims.CustomerID)

        c.Next()
    }
}
