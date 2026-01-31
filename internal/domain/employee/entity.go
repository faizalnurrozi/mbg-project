package employee

import (
	"time"

	"github.com/faizalnurrozi/mbg-project/internal/domain/branch"
	"github.com/faizalnurrozi/mbg-project/internal/domain/user"
)

// Employee represents a physical personnel record
type Employee struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name      string    `json:"name" gorm:"type:varchar(150);not null"`
	Position  string    `json:"position" gorm:"type:varchar(50);not null"`
	BranchID  string    `json:"branch_id" gorm:"type:varchar(36);not null"`
	UserID    *string   `json:"user_id" gorm:"type:varchar(36);unique"`
	Phone     string    `json:"phone" gorm:"type:varchar(20)"`
	Email     string    `json:"email" gorm:"type:varchar(100)"`
	Address   string    `json:"address" gorm:"type:text"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// Associations
	Branch *branch.Branch `json:"branch,omitempty" gorm:"foreignKey:BranchID"`
	User   *user.User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// DTOs

type CreateEmployeeInput struct {
	Name     string  `json:"name" validate:"required,min=2,max=150"`
	Position string  `json:"position" validate:"required"`
	BranchID string  `json:"branch_id" validate:"required"`
	UserID   *string `json:"user_id,omitempty"`
	Phone    string  `json:"phone"`
	Email    string  `json:"email" validate:"omitempty,email"`
	Address  string  `json:"address"`
}

type UpdateEmployeeInput struct {
	Name     *string `json:"name" validate:"omitempty,min=2,max=150"`
	Position *string `json:"position"`
	BranchID *string `json:"branch_id"`
	UserID   *string `json:"user_id,omitempty"`
	Phone    *string `json:"phone"`
	Email    *string `json:"email" validate:"omitempty,email"`
	Address  *string `json:"address"`
	IsActive *bool   `json:"is_active"`
}

type EmployeeFilter struct {
	BranchID *string
	Position *string
	Search   *string
	IsActive *bool
}
