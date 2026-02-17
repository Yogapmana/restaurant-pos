package domain

// OrderItem represents an item in an order
type OrderItem struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	OrderID   uint    `gorm:"not null;index" json:"order_id"`
	ProductID uint    `gorm:"not null;index" json:"product_id"`
	Quantity  int     `gorm:"not null" json:"quantity"`
	UnitPrice float64 `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	Subtotal  float64 `gorm:"type:decimal(12,2);not null" json:"subtotal"`
	Product   Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

// TableName specifies the table name for OrderItem
func (OrderItem) TableName() string {
	return "order_items"
}

// CalculateSubtotal calculates the subtotal for the order item
func (oi *OrderItem) CalculateSubtotal() {
	oi.Subtotal = oi.UnitPrice * float64(oi.Quantity)
}

// NewOrderItem creates a new order item from a product
func NewOrderItem(product Product, quantity int) OrderItem {
	item := OrderItem{
		ProductID: product.ID,
		Quantity:  quantity,
		UnitPrice: product.Price,
	}
	item.CalculateSubtotal()
	return item
}
