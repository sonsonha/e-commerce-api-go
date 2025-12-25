package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sonsonha/e-commerce-api-go/internal/models"
	"github.com/sonsonha/e-commerce-api-go/internal/services"
)

type ProductHandler struct {
	productService *services.ProductService
}

func NewProductHandler(productService *services.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// List handles GET /api/v1/products
// Features: Pagination, Filtering, Sorting
// HTTP Method: GET (idempotent - calling multiple times yields same result)
func (h *ProductHandler) List(c *gin.Context) {
	var params models.ProductQueryParams

	// Bind query parameters
	// Gin automatically parses query string (?page=1&page_size=20&category=electronics)
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid query parameters",
			"details": err.Error(),
		})
		return
	}

	products, total, err := h.productService.List(c.Request.Context(), &params)
	if err != nil {
		handleError(c, err)
		return
	}

	// Calculate pagination metadata
	page := 1
	pageSize := 20
	if params.Page > 0 {
		page = params.Page
	}
	if params.PageSize > 0 {
		pageSize = params.PageSize
	}

	totalPages := (total + pageSize - 1) / pageSize // Ceiling division

	c.JSON(http.StatusOK, gin.H{
		"data": products,
		"pagination": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// GetByID handles GET /api/v1/products/:id
// HTTP Method: GET
// Status Code: 200 OK or 404 Not Found
func (h *ProductHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product ID"})
		return
	}

	product, err := h.productService.GetByID(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

// Create handles POST /api/v1/products
// HTTP Method: POST (creates new resource)
// Status Code: 201 Created
// Requires: Admin only (middleware will check)
func (h *ProductHandler) Create(c *gin.Context) {
	var req models.ProductCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	product, err := h.productService.Create(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": product})
}

// Update handles PUT /api/v1/products/:id
// HTTP Method: PUT (replaces entire resource)
// Status Code: 200 OK
// Requires: Admin only
func (h *ProductHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product ID"})
		return
	}

	var req models.ProductUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	product, err := h.productService.Update(c.Request.Context(), id, &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

// Delete handles DELETE /api/v1/products/:id
// HTTP Method: DELETE
// Status Code: 204 No Content (or 200 OK with message)
// Requires: Admin only
func (h *ProductHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product ID"})
		return
	}

	if err := h.productService.Delete(c.Request.Context(), id); err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product deleted successfully"})
}

// GetTopProducts handles GET /api/v1/products/top
// Uses Redis Sorted Set for leaderboard
func (h *ProductHandler) GetTopProducts(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil || limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	productIDs, err := h.productService.GetTopProducts(c.Request.Context(), limit)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": productIDs,
	})
}
