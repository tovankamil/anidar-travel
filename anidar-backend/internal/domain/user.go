package domain

import (
	"time"

	"github.com/google/uuid"
)

// User Role Constants
const (
	RoleSuperAdmin = "super_admin"
	RoleFinance    = "finance"
	RoleLogistics  = "logistics"
	RoleAgent      = "agent"
	RoleJamaah     = "jamaah"
	RoleAdminIT    = "admin_it"
)

// User represents the system identity in PostgreSQL users table
type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name         string    `gorm:"type:varchar(150);not null" json:"name"`
	Email        string    `gorm:"type:varchar(150);uniqueIndex;not null" json:"email"`
	Phone        string    `gorm:"type:varchar(30);uniqueIndex;not null" json:"phone"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	Role         string    `gorm:"type:varchar(30);not null" json:"role"`
	IsActive     bool      `gorm:"default:true;not null" json:"is_active"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	Agent *Agent `gorm:"foreignKey:UserID" json:"agent,omitempty"`
}

func (User) TableName() string {
	return "users"
}
