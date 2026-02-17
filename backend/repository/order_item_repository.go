package repository

import (
	"restoran_pos/domain"
	"time"

	"gorm.io/gorm"
)

// OrderItemRepository handles database operations for order items
type OrderItemRepository struct {
	db *gorm.DB
}

// NewOrderItemRepository creates a new OrderItemRepository
func NewOrderItemRepository(db *gorm.DB) *OrderItemRepository {
	return &OrderItemRepository{db: db}
}

// FindByOrderID returns all items for an order
func (r *OrderItemRepository) FindByOrderID(orderID uint) ([]domain.OrderItem, error) {
	var items []domain.OrderItem
	err := r.db.Preload("Product").Where("order_id = ?", orderID).Find(&items).Error
	return items, err
}

// Create creates a new order item
func (r *OrderItemRepository) Create(item *domain.OrderItem) error {
	return r.db.Create(item).Error
}

// CreateBatch creates multiple order items
func (r *OrderItemRepository) CreateBatch(items []domain.OrderItem) error {
	return r.db.Create(&items).Error
}

// Delete deletes an order item by ID
func (r *OrderItemRepository) Delete(id uint) error {
	return r.db.Delete(&domain.OrderItem{}, id).Error
}

// DeleteByOrderID deletes all items for an order
func (r *OrderItemRepository) DeleteByOrderID(orderID uint) error {
	return r.db.Where("order_id = ?", orderID).Delete(&domain.OrderItem{}).Error
}

// BestSellingProducts represents the result of best selling products query
type BestSellingProduct struct {
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"`
	CategoryID  uint    `json:"category_id"`
	TotalQty    int     `json:"total_qty"`
	TotalSales  float64 `json:"total_sales"`
}

// GetBestSellingProducts returns the best selling products within a date range
func (r *OrderItemRepository) GetBestSellingProducts(start, end time.Time, limit int) ([]BestSellingProduct, error) {
	var results []BestSellingProduct
	
	err := r.db.Table("order_items").
		Select("order_items.product_id, products.name as product_name, products.category_id, SUM(order_items.quantity) as total_qty, SUM(order_items.subtotal) as total_sales").
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Joins("JOIN products ON products.id = order_items.product_id").
		Where("orders.status = ? AND orders.created_at >= ? AND orders.created_at <= ?", domain.StatusPaid, start, end).
		Group("order_items.product_id, products.name, products.category_id").
		Order("total_qty DESC").
		Limit(limit).
		Scan(&results).Error
	
	return results, err
}

// WithTx returns a new OrderItemRepository with the given transaction
func (r *OrderItemRepository) WithTx(tx *gorm.DB) *OrderItemRepository {
	return &OrderItemRepository{db: tx}
}
