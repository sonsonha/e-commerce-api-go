package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sonsonha/e-commerce-api-go/internal/cache"
	"github.com/sonsonha/e-commerce-api-go/internal/errors"
	"github.com/sonsonha/e-commerce-api-go/internal/models"
	"github.com/sonsonha/e-commerce-api-go/internal/repositories"
)

// ProductService is business logic layer for products
// Implements Cache-aside pattern (Lazy Loading)
type ProductService struct {
	productRepo  repositories.ProductRepository
	cacheService *cache.CacheService
}

func NewProductService(productRepo repositories.ProductRepository, cacheService *cache.CacheService) *ProductService {
	return &ProductService{
		productRepo:  productRepo,
		cacheService: cacheService,
	}
}

// GetByID retrieves product by ID with caching
// Cache-aside pattern:
// 1. Check cache first
// 2. If cache miss, query database
// 3. Store in cache for next time
func (s *ProductService) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	// Cache key
	cacheKey := fmt.Sprintf("product:%s", id.String())

	// Try get from cache
	cachedData, err := s.cacheService.Get(ctx, cacheKey)
	if err == nil {
		// Cache hit - parse JSON
		var product models.Product
		if err := json.Unmarshal([]byte(cachedData), &product); err == nil {
			return &product, nil
		}
		// If parse error, continue to query DB
	}

	// Cache miss - query database
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to get product", Err: err}
	}
	if product == nil {
		return nil, &errors.ErrNotFound{Resource: "product", ID: id.String()}
	}

	// Store in cache with TTL
	// TTL ensures cache automatically expires after 5 minutes
	// This is important to ensure data doesn't become stale
	productJSON, _ := json.Marshal(product)
	_ = s.cacheService.Set(ctx, cacheKey, string(productJSON), 5*time.Minute)

	return product, nil
}

// List retrieves products with pagination and filtering
func (s *ProductService) List(ctx context.Context, params *models.ProductQueryParams) ([]*models.Product, int, error) {
	products, total, err := s.productRepo.List(ctx, params)
	if err != nil {
		return nil, 0, &errors.ErrInternal{Message: "failed to list products", Err: err}
	}

	return products, total, nil
}

// Create creates a new product
// Admin only - authorization is checked at handler layer
func (s *ProductService) Create(ctx context.Context, req *models.ProductCreateRequest) (*models.Product, error) {
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		ImageURL:    req.ImageURL,
	}

	if err := s.productRepo.Create(ctx, product); err != nil {
		return nil, &errors.ErrInternal{Message: "failed to create product", Err: err}
	}

	// Invalidate cache if exists
	// (In practice, could cache list products with more complex key)

	return product, nil
}

// Update updates product
func (s *ProductService) Update(ctx context.Context, id uuid.UUID, req *models.ProductUpdateRequest) (*models.Product, error) {
	// Get current product
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to get product", Err: err}
	}
	if product == nil {
		return nil, &errors.ErrNotFound{Resource: "product", ID: id.String()}
	}

	// Update provided fields (partial update)
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
	if req.Category != nil {
		product.Category = *req.Category
	}
	if req.ImageURL != nil {
		product.ImageURL = *req.ImageURL
	}

	if err := s.productRepo.Update(ctx, product); err != nil {
		return nil, &errors.ErrInternal{Message: "failed to update product", Err: err}
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%s", id.String())
	_ = s.cacheService.Delete(ctx, cacheKey)

	return product, nil
}

// Delete deletes product
func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	// Check product exists
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return &errors.ErrInternal{Message: "failed to get product", Err: err}
	}
	if product == nil {
		return &errors.ErrNotFound{Resource: "product", ID: id.String()}
	}

	if err := s.productRepo.Delete(ctx, id); err != nil {
		return &errors.ErrInternal{Message: "failed to delete product", Err: err}
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%s", id.String())
	_ = s.cacheService.Delete(ctx, cacheKey)

	return nil
}

// UpdateProductSales updates product sales count in Redis Sorted Set
// Sorted Set is used to create top products leaderboard
func (s *ProductService) UpdateProductSales(ctx context.Context, productID uuid.UUID, quantity int) error {
	// Sorted Set key
	leaderboardKey := "product_sales_leaderboard"

	// Increment score (sales count) of product
	// ZINCRBY increments member score, creates member if doesn't exist
	currentScore, err := s.cacheService.ZScore(ctx, leaderboardKey, productID.String())
	if err != nil {
		// Product not in leaderboard yet, set score = quantity
		return s.cacheService.ZAdd(ctx, leaderboardKey, float64(quantity), productID.String())
	}

	// Product exists, increment score
	return s.cacheService.ZAdd(ctx, leaderboardKey, currentScore+float64(quantity), productID.String())
}

// GetTopProducts retrieves top N best-selling products from Redis Sorted Set
func (s *ProductService) GetTopProducts(ctx context.Context, limit int64) ([]string, error) {
	leaderboardKey := "product_sales_leaderboard"

	// ZREVRANGE gets top N products (sorted by score descending)
	// -1 means to the end
	productIDs, err := s.cacheService.ZRevRange(ctx, leaderboardKey, 0, limit-1)
	if err != nil {
		return nil, fmt.Errorf("failed to get top products: %w", err)
	}

	return productIDs, nil
}
