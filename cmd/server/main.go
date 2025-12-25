package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sonsonha/e-commerce-api-go/internal/cache"
	"github.com/sonsonha/e-commerce-api-go/internal/config"
	"github.com/sonsonha/e-commerce-api-go/internal/database"
	"github.com/sonsonha/e-commerce-api-go/internal/handlers"
	"github.com/sonsonha/e-commerce-api-go/internal/middleware"
	"github.com/sonsonha/e-commerce-api-go/internal/repositories"
	"github.com/sonsonha/e-commerce-api-go/internal/services"
	"github.com/sonsonha/e-commerce-api-go/internal/utils"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Connect to Redis
	if err := cache.Connect(&cfg.Redis); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer cache.Close()

	// Initialize services
	jwtService := utils.NewJWTService(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)
	cacheService := cache.NewCacheService()

	// Initialize repositories
	userRepo := repositories.NewUserRepository()
	productRepo := repositories.NewProductRepository()
	orderRepo := repositories.NewOrderRepository()

	// Initialize services
	userService := services.NewUserService(userRepo, jwtService)
	productService := services.NewProductService(productRepo, cacheService)
	orderService := services.NewOrderService(orderRepo, productRepo, productService)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userService)
	productHandler := handlers.NewProductHandler(productService)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Setup router
	router := setupRouter(cfg, authHandler, productHandler, orderHandler, jwtService)

	// Create HTTP server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
		// Timeouts to prevent resource leaks
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	// Allows main goroutine to continue for shutdown handling
	go func() {
		log.Printf("Server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	// Wait for interrupt signal (Ctrl+C) or SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Context with timeout to ensure shutdown doesn't take too long
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown server gracefully
	// Allows in-flight requests to complete
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// setupRouter configures all routes
func setupRouter(
	cfg *config.Config,
	authHandler *handlers.AuthHandler,
	productHandler *handlers.ProductHandler,
	orderHandler *handlers.OrderHandler,
	jwtService *utils.JWTService,
) *gin.Engine {
	// Set Gin mode
	if cfg.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	// Recovery middleware must be placed first to catch panic
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.LoggerMiddleware())

	// Health check endpoint (no auth required)
	router.GET("/health", healthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			// Protected route
			auth.GET("/me", middleware.AuthMiddleware(jwtService), authHandler.GetMe)
		}

		// Product routes
		products := v1.Group("/products")
		{
			// Public routes
			products.GET("", productHandler.List)
			products.GET("/:id", productHandler.GetByID)
			products.GET("/top", productHandler.GetTopProducts)

			// Admin only routes
			adminProducts := products.Group("", middleware.AuthMiddleware(jwtService), middleware.AdminMiddleware())
			{
				adminProducts.POST("", productHandler.Create)
				adminProducts.PUT("/:id", productHandler.Update)
				adminProducts.DELETE("/:id", productHandler.Delete)
			}
		}

		// Order routes (protected)
		orders := v1.Group("/orders", middleware.AuthMiddleware(jwtService))
		{
			orders.POST("", orderHandler.Create)
			orders.GET("", orderHandler.List)
			orders.GET("/:id", orderHandler.GetByID)
			orders.PATCH("/:id/status", orderHandler.UpdateStatus)
		}
	}

	return router
}

// healthCheck endpoint to check server and dependencies
func healthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Check database
	dbHealthy := database.HealthCheck(ctx) == nil

	// Check Redis
	redisHealthy := cache.HealthCheck(ctx) == nil

	status := http.StatusOK
	if !dbHealthy || !redisHealthy {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"status":   "ok",
		"database": dbHealthy,
		"redis":    redisHealthy,
	})
}
