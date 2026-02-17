package routes

import (
	"net/http"
	"restoran_pos/handler"
	"restoran_pos/middleware"
	"restoran_pos/service"
	"restoran_pos/websocket"

	"github.com/gin-gonic/gin"
)

// Router holds all the route handlers
type Router struct {
	CategoryHandler  *handler.CategoryHandler
	ProductHandler   *handler.ProductHandler
	OrderHandler     *handler.OrderHandler
	ReportHandler    *handler.ReportHandler
	AuthHandler      *handler.AuthHandler
	AuthService      *service.AuthService
	WebSocketHandler *handler.WebSocketHandler
	Hub              *websocket.Hub
}

// NewRouter creates a new Router
func NewRouter(
	categoryHandler *handler.CategoryHandler,
	productHandler *handler.ProductHandler,
	orderHandler *handler.OrderHandler,
	reportHandler *handler.ReportHandler,
	authHandler *handler.AuthHandler,
	authService *service.AuthService,
	websocketHandler *handler.WebSocketHandler,
	hub *websocket.Hub,
) *Router {
	return &Router{
		CategoryHandler:  categoryHandler,
		ProductHandler:   productHandler,
		OrderHandler:     orderHandler,
		ReportHandler:    reportHandler,
		AuthHandler:      authHandler,
		AuthService:      authService,
		WebSocketHandler: websocketHandler,
		Hub:              hub,
	}
}

// SetupRoutes configures all the routes
func (r *Router) SetupRoutes(engine *gin.Engine) {
	// Middleware
	engine.Use(middleware.ErrorHandler())
	engine.Use(middleware.CORSMiddleware())
	engine.Use(middleware.RequestLogger())

	// Health check endpoint
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "restoran-pos-api",
		})
	})

	// API v1 routes
	api := engine.Group("/api/v1")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/login", r.AuthHandler.Login)
		}

		// Protected routes (require authentication)
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(r.AuthService))
		{
			// Auth - get current user
			protected.GET("/auth/me", r.AuthHandler.GetMe)

			// Category routes
			categories := protected.Group("/categories")
			{
				categories.GET("", r.CategoryHandler.GetAll)
				categories.GET("/:id", r.CategoryHandler.GetByID)
				categories.POST("", r.CategoryHandler.Create)
				categories.PUT("/:id", r.CategoryHandler.Update)
				categories.DELETE("/:id", r.CategoryHandler.Delete)
			}

			// Product routes
			products := protected.Group("/products")
			{
				products.GET("", r.ProductHandler.GetAll)
				products.GET("/low-stock", r.ProductHandler.GetLowStock)
				products.GET("/category/:id", r.ProductHandler.GetByCategory)
				products.GET("/:id", r.ProductHandler.GetByID)
				products.POST("", r.ProductHandler.Create)
				products.PUT("/:id", r.ProductHandler.Update)
				products.PATCH("/:id/stock", r.ProductHandler.UpdateStock)
				products.POST("/:id/restock", r.ProductHandler.AddStock)
				products.DELETE("/:id", r.ProductHandler.Delete)
			}

			// Order routes
			orders := protected.Group("/orders")
			{
				orders.GET("", r.OrderHandler.GetAll)
				orders.GET("/pending", r.OrderHandler.GetPending)
				orders.GET("/invoice/:invoiceId", r.OrderHandler.GetByInvoice)
				orders.GET("/:id", r.OrderHandler.GetByID)
				orders.POST("", r.OrderHandler.Create)
				orders.POST("/:id/pay", r.OrderHandler.ProcessPayment)
				orders.PATCH("/:id/cancel", r.OrderHandler.CancelOrder)
			}

			// Report routes (Admin only)
			reports := protected.Group("/reports")
			reports.Use(middleware.AdminOnly())
			{
				reports.GET("/dashboard", r.ReportHandler.GetDashboard)
				reports.GET("/sales", r.ReportHandler.GetSalesReport)
				reports.GET("/products", r.ReportHandler.GetProductReport)
				reports.GET("/stock", r.ReportHandler.GetStockReport)
			}
		}

		// Public routes (no authentication required)
		public := api.Group("/public")
		{
			// Get menu for customers
			public.GET("/menu", r.ProductHandler.GetAll)
			
			// Create order from customer
			public.POST("/orders", r.OrderHandler.Create)
		}
	}

	// WebSocket endpoint
	engine.GET("/ws", r.WebSocketHandler.HandleWebSocket)
}
