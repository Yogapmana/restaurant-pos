package repository

import (
	"restoran_pos/domain"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserRepository handles database operations for users
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByID returns a user by ID
func (r *UserRepository) FindByID(id uint) (*domain.User, error) {
	var user domain.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByUsername returns a user by username
func (r *UserRepository) FindByUsername(username string) (*domain.User, error) {
	var user domain.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Create creates a new user
func (r *UserRepository) Create(user *domain.User) error {
	return r.db.Create(user).Error
}

// FindAll returns all users
func (r *UserRepository) FindAll() ([]domain.User, error) {
	var users []domain.User
	err := r.db.Order("id ASC").Find(&users).Error
	return users, err
}

// Seed seeds default users if they don't exist
func (r *UserRepository) Seed() error {
	defaultUsers := []struct {
		Username string
		Password string
		Name     string
		Role     domain.UserRole
	}{
		{"admin", "admin123", "Administrator", domain.RoleAdmin},
		{"kasir", "kasir123", "Kasir 01", domain.RoleKasir},
	}

	for _, u := range defaultUsers {
		var existing domain.User
		err := r.db.Where("username = ?", u.Username).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			// Hash password
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
			if err != nil {
				return err
			}

			user := domain.User{
				Username: u.Username,
				Password: string(hashedPassword),
				Name:     u.Name,
				Role:     u.Role,
			}
			if err := r.db.Create(&user).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
