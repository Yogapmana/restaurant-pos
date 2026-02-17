package domain

import "time"

// Category represents a product category
type Category struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(50);not null;unique" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Products  []Product `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}

// TableName specifies the table name for Category
func (Category) TableName() string {
	return "categories"
}

// DefaultCategories returns the default categories for seeding
func DefaultCategories() []Category {
	return []Category{
		{Name: "Makanan Utama"},
		{Name: "Appetizer"},
		{Name: "Minuman"},
	}
}
