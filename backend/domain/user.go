package domain

import "time"

// UserRole represents user roles
type UserRole string

const (
	RoleKasir UserRole = "KASIR"
	RoleAdmin UserRole = "ADMIN"
)

// User represents a system user
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"type:varchar(50);unique;not null" json:"username"`
	Password  string    `gorm:"type:varchar(255);not null" json:"-"` // Never expose password
	Name      string    `gorm:"type:varchar(100);not null" json:"name"`
	Role      UserRole  `gorm:"type:varchar(20);not null" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName specifies the table name for User
func (User) TableName() string {
	return "users"
}

// IsAdmin checks if user is admin
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsKasir checks if user is kasir
func (u *User) IsKasir() bool {
	return u.Role == RoleKasir
}
