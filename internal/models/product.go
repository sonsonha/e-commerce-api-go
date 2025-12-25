package models

import (
	"time"

	"github.com/google/uuid"
)

// Product model represents a product
type Product struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Price       float64   `json:"price" db:"price"`
	Stock       int       `json:"stock" db:"stock"`
	Category    string    `json:"category" db:"category"`
	ImageURL    string    `json:"image_url" db:"image_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// ProductCreateRequest is DTO for product creation request
type ProductCreateRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"gte=0"`
	Category    string  `json:"category"`
	ImageURL    string  `json:"image_url"`
}

// ProductUpdateRequest is DTO for product update request
// Uses pointers for optional fields (nil = no update)
type ProductUpdateRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Price       *float64 `json:"price"`
	Stock       *int     `json:"stock"`
	Category    *string  `json:"category"`
	ImageURL    *string  `json:"image_url"`
}

// ProductQueryParams is DTO for query parameters (pagination, filtering, sorting)
type ProductQueryParams struct {
	Page      int    `form:"page" binding:"omitempty,min=1"`
	PageSize  int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	Category  string `form:"category"`
	SortBy    string `form:"sort_by"`    // "price", "name", "created_at"
	SortOrder string `form:"sort_order"` // "asc", "desc"
}

// IsInStock checks if product is in stock
func (p *Product) IsInStock() bool {
	return p.Stock > 0
}

// CanPurchase checks if the specified quantity can be purchased
func (p *Product) CanPurchase(quantity int) bool {
	return p.Stock >= quantity && quantity > 0
}
