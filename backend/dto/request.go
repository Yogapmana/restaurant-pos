package dto

// CreateCategoryRequest represents request for creating a category
type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

// UpdateCategoryRequest represents request for updating a category
type UpdateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

// CreateProductRequest represents request for creating a product
type CreateProductRequest struct {
	CategoryID uint    `json:"category_id" binding:"required"`
	Name       string  `json:"name" binding:"required"`
	Price      float64 `json:"price" binding:"required,gt=0"`
	Stock      int     `json:"stock" binding:"gte=0"`
	ImageURL   string  `json:"image_url"`
}

// UpdateProductRequest represents request for updating a product
type UpdateProductRequest struct {
	CategoryID uint    `json:"category_id" binding:"required"`
	Name       string  `json:"name" binding:"required"`
	Price      float64 `json:"price" binding:"required,gt=0"`
	Stock      int     `json:"stock" binding:"gte=0"`
	ImageURL   string  `json:"image_url"`
}

// UpdateStockRequest represents request for updating product stock
type UpdateStockRequest struct {
	Stock int `json:"stock" binding:"gte=0"`
}

// AddStockRequest represents request for adding stock
type AddStockRequest struct {
	Amount int `json:"amount" binding:"required,gt=0"`
}

// OrderItemRequest represents an item in create order request
type OrderItemRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

// CreateOrderRequest represents request for creating an order
type CreateOrderRequest struct {
	CustomerName string             `json:"customer_name"`
	Items        []OrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

// PaymentRequest represents request for processing payment
type PaymentRequest struct {
	Method       string  `json:"method" binding:"required,oneof=CASH DEBIT CREDIT"`
	CashReceived float64 `json:"cash_received"`
	PaymentRef   string  `json:"payment_ref"`
}

// DateRangeRequest represents date range query parameters
type DateRangeRequest struct {
	StartDate string `form:"start_date" binding:"required"`
	EndDate   string `form:"end_date" binding:"required"`
}
