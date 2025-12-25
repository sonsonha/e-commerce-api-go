package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sonsonha/e-commerce-api-go/internal/errors"
	"github.com/sonsonha/e-commerce-api-go/internal/models"
	"github.com/sonsonha/e-commerce-api-go/internal/services"
)

// AuthHandler handles HTTP requests related to authentication
type AuthHandler struct {
	userService *services.UserService
}

func NewAuthHandler(userService *services.UserService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

// Register handles POST /api/v1/auth/register
// HTTP Method: POST (creates new resource)
// Status Code: 201 Created (on success)
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.UserCreateRequest

	// Bind and validate request body
	// Gin automatically validates according to struct tags (binding:"required,email")
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Call service layer
	user, tokenPair, err := h.userService.Register(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}

	// Return 201 Created with user data and tokens
	c.JSON(http.StatusCreated, gin.H{
		"user":  user,
		"token": tokenPair,
	})
}

// Login handles POST /api/v1/auth/login
// HTTP Method: POST
// Status Code: 200 OK
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.UserLoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	user, tokenPair, err := h.userService.Login(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"token": tokenPair,
	})
}

// RefreshToken handles POST /api/v1/auth/refresh
// HTTP Method: POST
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	tokenPair, err := h.userService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenPair,
	})
}

// GetMe handles GET /api/v1/auth/me
// HTTP Method: GET
// Requires authentication (middleware will check)
func (h *AuthHandler) GetMe(c *gin.Context) {
	// Get user ID from context (set by AuthMiddleware)
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Convert user ID
	userID, ok := userIDInterface.(uuid.UUID)
	if !ok {
		// If string, parse to UUID
		if userIDStr, ok := userIDInterface.(string); ok {
			var err error
			userID, err = uuid.Parse(userIDStr)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID"})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID type"})
			return
		}
	}

	user, err := h.userService.GetMe(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// handleError handles error and returns appropriate HTTP status code
// Common pattern to centralize error handling
func handleError(c *gin.Context, err error) {
	switch e := err.(type) {
	case *errors.ErrNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": e.Error()})
	case *errors.ErrUnauthorized:
		c.JSON(http.StatusUnauthorized, gin.H{"error": e.Error()})
	case *errors.ErrForbidden:
		c.JSON(http.StatusForbidden, gin.H{"error": e.Error()})
	case *errors.ErrBadRequest:
		c.JSON(http.StatusBadRequest, gin.H{"error": e.Error()})
	case *errors.ErrConflict:
		c.JSON(http.StatusConflict, gin.H{"error": e.Error()})
	case *errors.ErrInternal:
		// Log internal errors (trong production)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
