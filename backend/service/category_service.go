package service

import (
	"errors"
	"restoran_pos/domain"
	"restoran_pos/repository"

	"gorm.io/gorm"
)

// CategoryService handles business logic for categories
type CategoryService struct {
	repo *repository.CategoryRepository
}

// NewCategoryService creates a new CategoryService
func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

// GetAll returns all categories
func (s *CategoryService) GetAll() ([]domain.Category, error) {
	return s.repo.FindAll()
}

// GetByID returns a category by ID
func (s *CategoryService) GetByID(id uint) (*domain.Category, error) {
	category, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return category, nil
}

// Create creates a new category
func (s *CategoryService) Create(name string) (*domain.Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}

	// Check if category already exists
	existing, _ := s.repo.FindByName(name)
	if existing != nil {
		return nil, errors.New("category with this name already exists")
	}

	category := &domain.Category{Name: name}
	if err := s.repo.Create(category); err != nil {
		return nil, err
	}
	return category, nil
}

// Update updates an existing category
func (s *CategoryService) Update(id uint, name string) (*domain.Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}

	category, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	// Check if another category has the same name
	existing, _ := s.repo.FindByName(name)
	if existing != nil && existing.ID != id {
		return nil, errors.New("category with this name already exists")
	}

	category.Name = name
	if err := s.repo.Update(category); err != nil {
		return nil, err
	}
	return category, nil
}

// Delete deletes a category by ID
func (s *CategoryService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("category not found")
		}
		return err
	}
	return s.repo.Delete(id)
}

// Seed seeds default categories
func (s *CategoryService) Seed() error {
	return s.repo.Seed()
}
