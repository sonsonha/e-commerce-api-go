package models

import (
	"time"

	"github.com/google/uuid"
)

// OrderStatus is type alias for order status
// Uses constants to avoid magic strings
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

// Order model represents an order
type Order struct {
	ID              uuid.UUID   `json:"id" db:"id"`
	UserID          uuid.UUID   `json:"user_id" db:"user_id"`
	TotalAmount     float64     `json:"total_amount" db:"total_amount"`
	Status          OrderStatus `json:"status" db:"status"`
	ShippingAddress string      `json:"shipping_address" db:"shipping_address"`
	CreatedAt       time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at" db:"updated_at"`
	// Items is a slice containing items in the order
	// This is a one-to-many relationship
	Items []OrderItem `json:"items,omitempty"`
}

// OrderItem model represents an item in an order
type OrderItem struct {
	ID        uuid.UUID `json:"id" db:"id"`
	OrderID   uuid.UUID `json:"order_id" db:"order_id"`
	ProductID uuid.UUID `json:"product_id" db:"product_id"`
	Quantity  int       `json:"quantity" db:"quantity"`
	Price     float64   `json:"price" db:"price"` // Price at the time of order (snapshot)
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// Product is product information (joined from products table)
	Product *Product `json:"product,omitempty"`
}

// OrderCreateRequest is DTO for order creation request
type OrderCreateRequest struct {
	Items           []OrderItemRequest `json:"items" binding:"required,min=1,dive"`
	ShippingAddress string             `json:"shipping_address" binding:"required"`
}

// OrderItemRequest is DTO for item in order request
type OrderItemRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Quantity  int       `json:"quantity" binding:"required,min=1"`
}

// OrderStatusUpdateRequest is DTO for status update request
type OrderStatusUpdateRequest struct {
	Status OrderStatus `json:"status" binding:"required,oneof=pending processing completed cancelled"`
}

// CanUpdateStatus checks if status can be updated
// Business logic: can only update from pending -> processing -> completed
func (o *Order) CanUpdateStatus(newStatus OrderStatus) bool {
	switch o.Status {
	case OrderStatusPending:
		return newStatus == OrderStatusProcessing || newStatus == OrderStatusCancelled
	case OrderStatusProcessing:
		return newStatus == OrderStatusCompleted || newStatus == OrderStatusCancelled
	default:
		return false // completed and cancelled cannot be updated
	}
}
