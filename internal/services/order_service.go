package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sonsonha/e-commerce-api-go/internal/database"
	"github.com/sonsonha/e-commerce-api-go/internal/errors"
	"github.com/sonsonha/e-commerce-api-go/internal/models"
	"github.com/sonsonha/e-commerce-api-go/internal/repositories"
)

// OrderService is business logic layer for orders
// Implements Transaction and Concurrency patterns (Goroutines, Channels, Sync)
type OrderService struct {
	orderRepo      repositories.OrderRepository
	productRepo    repositories.ProductRepository
	productService *ProductService
}

func NewOrderService(
	orderRepo repositories.OrderRepository,
	productRepo repositories.ProductRepository,
	productService *ProductService,
) *OrderService {
	return &OrderService{
		orderRepo:      orderRepo,
		productRepo:    productRepo,
		productService: productService,
	}
}

// Create creates a new order with transaction
// Transaction ensures ACID properties:
// - Atomicity: All operations succeed or all rollback
// - Consistency: Database always in valid state
// - Isolation: Transactions don't affect each other
// - Durability: When committed, changes are persisted
func (s *OrderService) Create(ctx context.Context, userID uuid.UUID, req *models.OrderCreateRequest) (*models.Order, error) {
	// Begin transaction
	// BeginTx creates transaction with context for cancellation
	tx, err := database.DB.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.Serializable, // Highest isolation level
	})
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to begin transaction", Err: err}
	}

	// Defer rollback on error
	// defer ensures rollback is called even on panic
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	// Validate and calculate total amount
	var totalAmount float64
	var orderItems []models.OrderItem

	// Validate each item and calculate total
	for _, itemReq := range req.Items {
		// Get product from database (within transaction)
		product, err := s.productRepo.GetByID(ctx, itemReq.ProductID)
		if err != nil {
			return nil, &errors.ErrInternal{Message: "failed to get product", Err: err}
		}
		if product == nil {
			return nil, &errors.ErrNotFound{
				Resource: "product",
				ID:       itemReq.ProductID.String(),
			}
		}

		// Check stock
		if !product.CanPurchase(itemReq.Quantity) {
			return nil, &errors.ErrBadRequest{
				Message: fmt.Sprintf("insufficient stock for product %s", product.Name),
			}
		}

		// Calculate total
		itemTotal := product.Price * float64(itemReq.Quantity)
		totalAmount += itemTotal

		// Create order item
		orderItem := models.OrderItem{
			ProductID: product.ID,
			Quantity:  itemReq.Quantity,
			Price:     product.Price, // Snapshot price at time of order
		}
		orderItems = append(orderItems, orderItem)
	}

	// Create order
	order := &models.Order{
		UserID:          userID,
		TotalAmount:     totalAmount,
		Status:          models.OrderStatusPending,
		ShippingAddress: req.ShippingAddress,
	}

	// Insert order (trong transaction)
	orderQuery := `
		INSERT INTO orders (user_id, total_amount, status, shipping_address)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRow(ctx, orderQuery,
		order.UserID,
		order.TotalAmount,
		order.Status,
		order.ShippingAddress,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to create order", Err: err}
	}

	// Insert order items and update stock (within transaction)
	for i := range orderItems {
		orderItems[i].OrderID = order.ID

		// Insert order item
		itemQuery := `
			INSERT INTO order_items (order_id, product_id, quantity, price)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at
		`
		err = tx.QueryRow(ctx, itemQuery,
			orderItems[i].OrderID,
			orderItems[i].ProductID,
			orderItems[i].Quantity,
			orderItems[i].Price,
		).Scan(&orderItems[i].ID, &orderItems[i].CreatedAt)
		if err != nil {
			return nil, &errors.ErrInternal{Message: "failed to create order item", Err: err}
		}

		// Update stock (trong transaction)
		// Use WHERE stock >= quantity to ensure no race condition
		updateStockQuery := `
			UPDATE products
			SET stock = stock - $1, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2 AND stock >= $1
		`
		result, err := tx.Exec(ctx, updateStockQuery, orderItems[i].Quantity, orderItems[i].ProductID)
		if err != nil {
			return nil, &errors.ErrInternal{Message: "failed to update stock", Err: err}
		}
		if result.RowsAffected() == 0 {
			return nil, &errors.ErrBadRequest{
				Message: fmt.Sprintf("insufficient stock for product %s", orderItems[i].ProductID),
			}
		}
	}

	// Commit transaction
	// If commit successful, all changes are persisted
	if err = tx.Commit(ctx); err != nil {
		return nil, &errors.ErrInternal{Message: "failed to commit transaction", Err: err}
	}

	order.Items = orderItems

	// Update product sales in Redis (async, non-blocking)
	// Use goroutine to avoid blocking response
	go func() {
		// Create new context with timeout to avoid goroutine leak
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		for _, item := range orderItems {
			_ = s.productService.UpdateProductSales(ctx, item.ProductID, item.Quantity)
		}
	}()

	return order, nil
}

// ProcessOrder processes order (transition from pending -> processing -> completed)
// Demonstrates concurrency patterns: Goroutines, Channels, Select, WaitGroup
func (s *OrderService) ProcessOrder(ctx context.Context, orderID uuid.UUID) error {
	// Get order
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return &errors.ErrInternal{Message: "failed to get order", Err: err}
	}
	if order == nil {
		return &errors.ErrNotFound{Resource: "order", ID: orderID.String()}
	}

	// Check status
	if order.Status != models.OrderStatusPending {
		return &errors.ErrBadRequest{Message: "order is not in pending status"}
	}

	// Update status to processing
	if err := s.orderRepo.UpdateStatus(ctx, orderID, models.OrderStatusProcessing); err != nil {
		return &errors.ErrInternal{Message: "failed to update order status", Err: err}
	}

	// Simulate order processing with concurrency
	// Use WaitGroup to wait for all goroutines to complete
	var wg sync.WaitGroup
	errChan := make(chan error, len(order.Items)) // Buffered channel

	// Process each item in parallel
	for _, item := range order.Items {
		wg.Add(1)
		go func(item models.OrderItem) {
			defer wg.Done()

			// Simulate processing (e.g., send email, update inventory, etc.)
			// In practice, these could be complex operations
			time.Sleep(100 * time.Millisecond) // Simulate work

			// If error, send to channel
			// Use channel to communicate between goroutines
			// errChan <- fmt.Errorf("failed to process item %s", item.ID)
		}(item)
	}

	// Wait for all goroutines to complete
	// WaitGroup ensures main goroutine waits for all child goroutines
	wg.Wait()
	close(errChan)

	// Check errors
	for err := range errChan {
		if err != nil {
			// If error, rollback status
			_ = s.orderRepo.UpdateStatus(ctx, orderID, models.OrderStatusPending)
			return &errors.ErrInternal{Message: "failed to process order", Err: err}
		}
	}

	// Update status to completed
	if err := s.orderRepo.UpdateStatus(ctx, orderID, models.OrderStatusCompleted); err != nil {
		return &errors.ErrInternal{Message: "failed to update order status", Err: err}
	}

	return nil
}

// ProcessOrdersBatch processes multiple orders in parallel
// Demonstrates: Goroutines, Channels, Select with timeout
func (s *OrderService) ProcessOrdersBatch(ctx context.Context, orderIDs []uuid.UUID) error {
	// Channel to receive results from goroutines
	resultChan := make(chan struct {
		orderID uuid.UUID
		err     error
	}, len(orderIDs))

	// Context with timeout to avoid processing too long
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Launch goroutines to process each order
	for _, orderID := range orderIDs {
		go func(id uuid.UUID) {
			err := s.ProcessOrder(ctx, id)
			resultChan <- struct {
				orderID uuid.UUID
				err     error
			}{orderID: id, err: err}
		}(orderID)
	}

	// Collect results with timeout
	var errors []error
	for i := 0; i < len(orderIDs); i++ {
		// Select allows waiting on multiple channels and timeout
		select {
		case result := <-resultChan:
			if result.err != nil {
				errors = append(errors, fmt.Errorf("order %s: %w", result.orderID, result.err))
			}
		case <-ctx.Done():
			// Timeout or context cancelled
			return fmt.Errorf("processing timeout: %w", ctx.Err())
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("some orders failed: %v", errors)
	}

	return nil
}

// GetByID retrieves order by ID
func (s *OrderService) GetByID(ctx context.Context, orderID uuid.UUID, userID uuid.UUID) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to get order", Err: err}
	}
	if order == nil {
		return nil, &errors.ErrNotFound{Resource: "order", ID: orderID.String()}
	}

	// Check authorization: user can only view their own orders
	// (except admin)
	// Authorization logic should be checked at handler layer, but this is an example

	return order, nil
}

// List retrieves user orders
func (s *OrderService) List(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*models.Order, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize
	orders, total, err := s.orderRepo.GetByUserID(ctx, userID, pageSize, offset)
	if err != nil {
		return nil, 0, &errors.ErrInternal{Message: "failed to list orders", Err: err}
	}

	return orders, total, nil
}

// UpdateStatus updates order status
func (s *OrderService) UpdateStatus(ctx context.Context, orderID uuid.UUID, status models.OrderStatus) error {
	// Get order
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return &errors.ErrInternal{Message: "failed to get order", Err: err}
	}
	if order == nil {
		return &errors.ErrNotFound{Resource: "order", ID: orderID.String()}
	}

	// Validate status transition
	if !order.CanUpdateStatus(status) {
		return &errors.ErrBadRequest{
			Message: fmt.Sprintf("cannot update status from %s to %s", order.Status, status),
		}
	}

	if err := s.orderRepo.UpdateStatus(ctx, orderID, status); err != nil {
		return &errors.ErrInternal{Message: "failed to update order status", Err: err}
	}

	return nil
}
