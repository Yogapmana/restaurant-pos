package service

import (
	"errors"
	"restoran_pos/domain"
	"restoran_pos/repository"

	"gorm.io/gorm"
)

const DefaultLowStockThreshold = 10

// ProductService handles business logic for products
type ProductService struct {
	repo     *repository.ProductRepository
	catRepo  *repository.CategoryRepository
}

// NewProductService creates a new ProductService
func NewProductService(repo *repository.ProductRepository, catRepo *repository.CategoryRepository) *ProductService {
	return &ProductService{
		repo:    repo,
		catRepo: catRepo,
	}
}

// ProductInput represents the input for creating/updating a product
type ProductInput struct {
	CategoryID uint    `json:"category_id" binding:"required"`
	Name       string  `json:"name" binding:"required"`
	Price      float64 `json:"price" binding:"required,gt=0"`
	Stock      int     `json:"stock" binding:"gte=0"`
	ImageURL   string  `json:"image_url"`
}

// GetAll returns all products
func (s *ProductService) GetAll() ([]domain.Product, error) {
	return s.repo.FindAll()
}

// GetByID returns a product by ID
func (s *ProductService) GetByID(id uint) (*domain.Product, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}
	return product, nil
}

// GetByCategoryID returns all products in a category
func (s *ProductService) GetByCategoryID(categoryID uint) ([]domain.Product, error) {
	// Verify category exists
	_, err := s.catRepo.FindByID(categoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return s.repo.FindByCategoryID(categoryID)
}

// GetLowStock returns products with low stock
func (s *ProductService) GetLowStock(threshold int) ([]domain.Product, error) {
	if threshold <= 0 {
		threshold = DefaultLowStockThreshold
	}
	return s.repo.FindLowStock(threshold)
}

// Create creates a new product
func (s *ProductService) Create(input ProductInput) (*domain.Product, error) {
	// Validate category exists
	_, err := s.catRepo.FindByID(input.CategoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	product := &domain.Product{
		CategoryID: input.CategoryID,
		Name:       input.Name,
		Price:      input.Price,
		Stock:      input.Stock,
		ImageURL:   input.ImageURL,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, err
	}

	// Reload to get category
	return s.repo.FindByID(product.ID)
}

// Update updates an existing product
func (s *ProductService) Update(id uint, input ProductInput) (*domain.Product, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	// Validate category exists if changed
	if input.CategoryID != product.CategoryID {
		_, err := s.catRepo.FindByID(input.CategoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category not found")
			}
			return nil, err
		}
	}

	product.CategoryID = input.CategoryID
	product.Name = input.Name
	product.Price = input.Price
	product.Stock = input.Stock
	product.ImageURL = input.ImageURL

	if err := s.repo.Update(product); err != nil {
		return nil, err
	}

	// Reload to get updated category
	return s.repo.FindByID(product.ID)
}

// UpdateStock updates the stock of a product
func (s *ProductService) UpdateStock(id uint, stock int) (*domain.Product, error) {
	if stock < 0 {
		return nil, errors.New("stock cannot be negative")
	}

	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	if err := s.repo.UpdateStock(id, stock); err != nil {
		return nil, err
	}

	product.Stock = stock
	return product, nil
}

// AddStock adds stock to a product (for restocking)
func (s *ProductService) AddStock(id uint, amount int) (*domain.Product, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	if err := s.repo.IncrementStock(id, amount); err != nil {
		return nil, err
	}

	product.Stock += amount
	return product, nil
}

// Delete deletes a product by ID
func (s *ProductService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return err
	}
	return s.repo.Delete(id)
}

// CheckLowStockAlert returns products that need restocking
func (s *ProductService) CheckLowStockAlert() ([]domain.Product, error) {
	return s.repo.FindLowStock(DefaultLowStockThreshold)
}
