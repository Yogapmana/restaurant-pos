package domain

import "time"

// Product represents a menu item
type Product struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CategoryID uint      `gorm:"not null;index" json:"category_id"`
	Name       string    `gorm:"type:varchar(100);not null" json:"name"`
	Price      float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Stock      int       `gorm:"default:0" json:"stock"`
	ImageURL   string    `gorm:"type:varchar(255)" json:"image_url"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Category   Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

// TableName specifies the table name for Product
func (Product) TableName() string {
	return "products"
}

// IsLowStock checks if the product stock is below threshold
func (p *Product) IsLowStock(threshold int) bool {
	return p.Stock <= threshold
}

// CanFulfillOrder checks if there's enough stock for the requested quantity
func (p *Product) CanFulfillOrder(quantity int) bool {
	return p.Stock >= quantity
}
