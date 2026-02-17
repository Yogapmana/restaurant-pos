package repository

import (
	"restoran_pos/domain"
	"time"

	"gorm.io/gorm"
)

// OrderRepository handles database operations for orders
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository creates a new OrderRepository
func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// FindAll returns all orders with their items
func (r *OrderRepository) FindAll() ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.Preload("OrderItems.Product").Order("created_at DESC").Find(&orders).Error
	return orders, err
}

// FindByID returns an order by ID with its items
func (r *OrderRepository) FindByID(id uint) (*domain.Order, error) {
	var order domain.Order
	err := r.db.Preload("OrderItems.Product").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByInvoiceID returns an order by invoice ID
func (r *OrderRepository) FindByInvoiceID(invoiceID string) (*domain.Order, error) {
	var order domain.Order
	err := r.db.Preload("OrderItems.Product").Where("invoice_id = ?", invoiceID).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByStatus returns orders with a specific status
func (r *OrderRepository) FindByStatus(status domain.OrderStatus) ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.Preload("OrderItems.Product").Where("status = ?", status).
		Order("created_at DESC").Find(&orders).Error
	return orders, err
}

// FindByDateRange returns orders within a date range
func (r *OrderRepository) FindByDateRange(start, end time.Time) ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.Preload("OrderItems.Product").
		Where("created_at >= ? AND created_at <= ?", start, end).
		Order("created_at DESC").Find(&orders).Error
	return orders, err
}

// FindPaidByDateRange returns paid orders within a date range
func (r *OrderRepository) FindPaidByDateRange(start, end time.Time) ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.Preload("OrderItems.Product").
		Where("status = ? AND created_at >= ? AND created_at <= ?", domain.StatusPaid, start, end).
		Order("created_at DESC").Find(&orders).Error
	return orders, err
}

// Create creates a new order with its items
func (r *OrderRepository) Create(order *domain.Order) error {
	return r.db.Create(order).Error
}

// Update updates an existing order
func (r *OrderRepository) Update(order *domain.Order) error {
	return r.db.Save(order).Error
}

// UpdateStatus updates the status of an order
func (r *OrderRepository) UpdateStatus(id uint, status domain.OrderStatus) error {
	return r.db.Model(&domain.Order{}).Where("id = ?", id).Update("status", status).Error
}

// GetDB returns the database connection for transaction handling
func (r *OrderRepository) GetDB() *gorm.DB {
	return r.db
}

// WithTx returns a new OrderRepository with the given transaction
func (r *OrderRepository) WithTx(tx *gorm.DB) *OrderRepository {
	return &OrderRepository{db: tx}
}

// GetTodayRevenue returns the total revenue for today
func (r *OrderRepository) GetTodayRevenue() (float64, error) {
	var total float64
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	
	err := r.db.Model(&domain.Order{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", domain.StatusPaid, today, tomorrow).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&total).Error
	
	return total, err
}

// GetTodayOrderCount returns the number of orders for today
func (r *OrderRepository) GetTodayOrderCount() (int64, error) {
	var count int64
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	
	err := r.db.Model(&domain.Order{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", domain.StatusPaid, today, tomorrow).
		Count(&count).Error
	
	return count, err
}
