package repository

import (
	"restoran_pos/domain"

	"gorm.io/gorm"
)

// ProductRepository handles database operations for products
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new ProductRepository
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// FindAll returns all products with their categories
func (r *ProductRepository) FindAll() ([]domain.Product, error) {
	var products []domain.Product
	err := r.db.Preload("Category").Order("id ASC").Find(&products).Error
	return products, err
}

// FindByID returns a product by ID with its category
func (r *ProductRepository) FindByID(id uint) (*domain.Product, error) {
	var product domain.Product
	err := r.db.Preload("Category").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByCategoryID returns all products in a category
func (r *ProductRepository) FindByCategoryID(categoryID uint) ([]domain.Product, error) {
	var products []domain.Product
	err := r.db.Preload("Category").Where("category_id = ?", categoryID).Order("name ASC").Find(&products).Error
	return products, err
}

// FindLowStock returns products with stock below threshold
func (r *ProductRepository) FindLowStock(threshold int) ([]domain.Product, error) {
	var products []domain.Product
	err := r.db.Preload("Category").Where("stock <= ?", threshold).Order("stock ASC").Find(&products).Error
	return products, err
}

// Create creates a new product
func (r *ProductRepository) Create(product *domain.Product) error {
	return r.db.Create(product).Error
}

// Update updates an existing product
func (r *ProductRepository) Update(product *domain.Product) error {
	return r.db.Save(product).Error
}

// UpdateStock updates the stock of a product
func (r *ProductRepository) UpdateStock(id uint, quantity int) error {
	return r.db.Model(&domain.Product{}).Where("id = ?", id).Update("stock", quantity).Error
}

// DecrementStock decrements the stock of a product by the given amount
func (r *ProductRepository) DecrementStock(id uint, amount int) error {
	return r.db.Model(&domain.Product{}).Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock - ?", amount)).Error
}

// IncrementStock increments the stock of a product by the given amount
func (r *ProductRepository) IncrementStock(id uint, amount int) error {
	return r.db.Model(&domain.Product{}).Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock + ?", amount)).Error
}

// Delete deletes a product by ID
func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Product{}, id).Error
}
