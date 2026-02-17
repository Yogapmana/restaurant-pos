package domain

import (
	"fmt"
	"time"
)

// PaymentMethod represents the payment method enum
type PaymentMethod string

const (
	PaymentCash   PaymentMethod = "CASH"
	PaymentDebit  PaymentMethod = "DEBIT"
	PaymentCredit PaymentMethod = "CREDIT"
)

// OrderStatus represents the order status enum
type OrderStatus string

const (
	StatusPending   OrderStatus = "PENDING"
	StatusPaid      OrderStatus = "PAID"
	StatusCancelled OrderStatus = "CANCELLED"
)

// TaxRate is the default tax rate (PPN 11%)
const TaxRate = 0.11

// Order represents a customer order
type Order struct {
	ID            uint          `gorm:"primaryKey" json:"id"`
	InvoiceID     string        `gorm:"type:varchar(50);unique;not null;index" json:"invoice_id"`
	CustomerName  string        `gorm:"type:varchar(100)" json:"customer_name"`
	Subtotal      float64       `gorm:"type:decimal(12,2);not null" json:"subtotal"`
	TaxAmount     float64       `gorm:"type:decimal(12,2);default:0" json:"tax_amount"`
	TotalAmount   float64       `gorm:"type:decimal(12,2);not null" json:"total_amount"`
	PaymentMethod PaymentMethod `gorm:"type:varchar(20)" json:"payment_method"`
	PaymentRef    string        `gorm:"type:varchar(100)" json:"payment_ref"`
	CashReceived  float64       `gorm:"type:decimal(12,2)" json:"cash_received"`
	ChangeAmount  float64       `gorm:"type:decimal(12,2)" json:"change_amount"`
	Status        OrderStatus   `gorm:"type:varchar(20);default:'PENDING';index" json:"status"`
	CreatedAt     time.Time     `gorm:"index" json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	OrderItems    []OrderItem   `gorm:"foreignKey:OrderID" json:"order_items,omitempty"`
}

// TableName specifies the table name for Order
func (Order) TableName() string {
	return "orders"
}

// GenerateInvoiceID generates a unique invoice ID
func GenerateInvoiceID() string {
	now := time.Now()
	return fmt.Sprintf("INV-%s-%d", now.Format("20060102150405"), now.UnixNano()%10000)
}

// CalculateTotals calculates subtotal, tax, and total amount
func (o *Order) CalculateTotals() {
	var subtotal float64
	for _, item := range o.OrderItems {
		subtotal += item.Subtotal
	}
	o.Subtotal = subtotal
	o.TaxAmount = subtotal * TaxRate
	o.TotalAmount = subtotal + o.TaxAmount
}

// ProcessCashPayment processes cash payment and calculates change
func (o *Order) ProcessCashPayment(cashReceived float64) error {
	if cashReceived < o.TotalAmount {
		return fmt.Errorf("insufficient cash: received %.2f, required %.2f", cashReceived, o.TotalAmount)
	}
	o.PaymentMethod = PaymentCash
	o.CashReceived = cashReceived
	o.ChangeAmount = cashReceived - o.TotalAmount
	o.Status = StatusPaid
	return nil
}

// ProcessNonCashPayment processes debit/credit payment
func (o *Order) ProcessNonCashPayment(method PaymentMethod, ref string) error {
	if method != PaymentDebit && method != PaymentCredit {
		return fmt.Errorf("invalid payment method: %s", method)
	}
	if ref == "" {
		return fmt.Errorf("payment reference is required for non-cash payment")
	}
	o.PaymentMethod = method
	o.PaymentRef = ref
	o.Status = StatusPaid
	return nil
}
