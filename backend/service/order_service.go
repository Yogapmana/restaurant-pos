package service

import (
	"errors"
	"restoran_pos/domain"
	"restoran_pos/repository"

	"gorm.io/gorm"
)

// OrderService handles business logic for orders
type OrderService struct {
	orderRepo     *repository.OrderRepository
	orderItemRepo *repository.OrderItemRepository
	productRepo   *repository.ProductRepository
	db            *gorm.DB
}

// NewOrderService creates a new OrderService
func NewOrderService(
	orderRepo *repository.OrderRepository,
	orderItemRepo *repository.OrderItemRepository,
	productRepo *repository.ProductRepository,
	db *gorm.DB,
) *OrderService {
	return &OrderService{
		orderRepo:     orderRepo,
		orderItemRepo: orderItemRepo,
		productRepo:   productRepo,
		db:            db,
	}
}

// OrderItemInput represents input for an order item
type OrderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

// CreateOrderInput represents input for creating an order
type CreateOrderInput struct {
	CustomerName string           `json:"customer_name"`
	Items        []OrderItemInput `json:"items" binding:"required,min=1"`
}

// PaymentInput represents input for processing payment
type PaymentInput struct {
	Method       domain.PaymentMethod `json:"method" binding:"required"`
	CashReceived float64              `json:"cash_received"`
	PaymentRef   string               `json:"payment_ref"`
}

// GetAll returns all orders
func (s *OrderService) GetAll() ([]domain.Order, error) {
	return s.orderRepo.FindAll()
}

// GetByID returns an order by ID
func (s *OrderService) GetByID(id uint) (*domain.Order, error) {
	order, err := s.orderRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}
	return order, nil
}

// GetByInvoiceID returns an order by invoice ID
func (s *OrderService) GetByInvoiceID(invoiceID string) (*domain.Order, error) {
	order, err := s.orderRepo.FindByInvoiceID(invoiceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}
	return order, nil
}

// GetPendingOrders returns all pending orders
func (s *OrderService) GetPendingOrders() ([]domain.Order, error) {
	return s.orderRepo.FindByStatus(domain.StatusPending)
}

// Create creates a new order
func (s *OrderService) Create(input CreateOrderInput) (*domain.Order, error) {
	if len(input.Items) == 0 {
		return nil, errors.New("order must have at least one item")
	}

	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create order items and validate products
	var orderItems []domain.OrderItem
	for _, item := range input.Items {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("product not found")
			}
			return nil, err
		}

		// Check stock
		if !product.CanFulfillOrder(item.Quantity) {
			tx.Rollback()
			return nil, errors.New("insufficient stock for product: " + product.Name)
		}

		orderItem := domain.NewOrderItem(*product, item.Quantity)
		orderItems = append(orderItems, orderItem)
	}

	// Create order
	order := &domain.Order{
		InvoiceID:    domain.GenerateInvoiceID(),
		CustomerName: input.CustomerName,
		Status:       domain.StatusPending,
		OrderItems:   orderItems,
	}
	order.CalculateTotals()

	// Save order with items
	orderRepoTx := s.orderRepo.WithTx(tx)
	if err := orderRepoTx.Create(order); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Decrement stock for each product
	productRepoTx := repository.NewProductRepository(tx)
	for _, item := range input.Items {
		if err := productRepoTx.DecrementStock(item.ProductID, item.Quantity); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload order with items
	return s.orderRepo.FindByID(order.ID)
}

// ProcessPayment processes payment for an order
func (s *OrderService) ProcessPayment(orderID uint, input PaymentInput) (*domain.Order, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}

	if order.Status != domain.StatusPending {
		return nil, errors.New("order is not pending")
	}

	switch input.Method {
	case domain.PaymentCash:
		if err := order.ProcessCashPayment(input.CashReceived); err != nil {
			return nil, err
		}
	case domain.PaymentDebit, domain.PaymentCredit:
		if err := order.ProcessNonCashPayment(input.Method, input.PaymentRef); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("invalid payment method")
	}

	if err := s.orderRepo.Update(order); err != nil {
		return nil, err
	}

	return order, nil
}

// CancelOrder cancels a pending order and restores stock
func (s *OrderService) CancelOrder(orderID uint) (*domain.Order, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}

	if order.Status != domain.StatusPending {
		return nil, errors.New("only pending orders can be cancelled")
	}

	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Restore stock for each item
	productRepoTx := repository.NewProductRepository(tx)
	for _, item := range order.OrderItems {
		if err := productRepoTx.IncrementStock(item.ProductID, item.Quantity); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Update order status
	order.Status = domain.StatusCancelled
	orderRepoTx := s.orderRepo.WithTx(tx)
	if err := orderRepoTx.Update(order); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return order, nil
}
