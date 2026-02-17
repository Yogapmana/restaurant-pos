package repository

import (
	"restoran_pos/domain"

	"gorm.io/gorm"
)

// CategoryRepository handles database operations for categories
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new CategoryRepository
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// FindAll returns all categories
func (r *CategoryRepository) FindAll() ([]domain.Category, error) {
	var categories []domain.Category
	err := r.db.Order("id ASC").Find(&categories).Error
	return categories, err
}

// FindByID returns a category by ID
func (r *CategoryRepository) FindByID(id uint) (*domain.Category, error) {
	var category domain.Category
	err := r.db.First(&category, id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// FindByName returns a category by name
func (r *CategoryRepository) FindByName(name string) (*domain.Category, error) {
	var category domain.Category
	err := r.db.Where("name = ?", name).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// Create creates a new category
func (r *CategoryRepository) Create(category *domain.Category) error {
	return r.db.Create(category).Error
}

// Update updates an existing category
func (r *CategoryRepository) Update(category *domain.Category) error {
	return r.db.Save(category).Error
}

// Delete deletes a category by ID
func (r *CategoryRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Category{}, id).Error
}

// Seed seeds default categories if they don't exist
func (r *CategoryRepository) Seed() error {
	for _, cat := range domain.DefaultCategories() {
		var existing domain.Category
		err := r.db.Where("name = ?", cat.Name).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			if err := r.db.Create(&cat).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
