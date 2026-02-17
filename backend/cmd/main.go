package main

import (
	"fmt"
	"log"
	"restoran_pos/config"
	"restoran_pos/domain"
	"restoran_pos/handler"
	"restoran_pos/repository"
	"restoran_pos/routes"
	"restoran_pos/service"
	"restoran_pos/websocket"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db, err := config.InitDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Auto-migrate database schemas
	log.Println("Running database migrations...")
	err = db.AutoMigrate(
		&domain.User{},
		&domain.Category{},
		&domain.Product{},
		&domain.Order{},
		&domain.OrderItem{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migrations completed")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	orderItemRepo := repository.NewOrderItemRepository(db)

	// Seed default data
	log.Println("Seeding default data...")
	if err := categoryRepo.Seed(); err != nil {
		log.Printf("Warning: Failed to seed categories: %v", err)
	}
	if err := userRepo.Seed(); err != nil {
		log.Printf("Warning: Failed to seed users: %v", err)
	}
	log.Println("Default data seeded (admin/admin123, kasir/kasir123)")

	// Initialize services
	authService := service.NewAuthService(userRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo, categoryRepo)
	orderService := service.NewOrderService(orderRepo, orderItemRepo, productRepo, db)
	reportService := service.NewReportService(orderRepo, orderItemRepo, productRepo)

	// Initialize WebSocket hub
	hub := websocket.NewHub()
	go hub.Run()

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService, hub)
	reportHandler := handler.NewReportHandler(reportService)
	websocketHandler := handler.NewWebSocketHandler(hub)

	// Initialize router
	router := routes.NewRouter(
		categoryHandler,
		productHandler,
		orderHandler,
		reportHandler,
		authHandler,
		authService,
		websocketHandler,
		hub,
	)

	// Setup Gin engine
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	router.SetupRoutes(engine)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on http://localhost%s", addr)
	log.Printf("API Documentation: http://localhost%s/api/v1", addr)
	log.Printf("Default users: admin/admin123 (Admin), kasir/kasir123 (Kasir)")

	if err := engine.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
