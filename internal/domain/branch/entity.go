package branch

import (
	"time"
)

// Branch represents a branch/location in the organization
type Branch struct {
	ID             string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Code           string    `json:"code" gorm:"uniqueIndex;type:varchar(20);not null"`
	Name           string    `json:"name" gorm:"type:varchar(100);not null"`
	Address        string    `json:"address" gorm:"type:text"`
	Phone          string    `json:"phone" gorm:"type:varchar(20)"`
	ParentBranchID *string   `json:"parent_branch_id,omitempty" gorm:"type:varchar(36);index"`
	ManagerID      *string   `json:"manager_id,omitempty" gorm:"type:varchar(36)"`
	Level          int       `json:"level" gorm:"default:0"` // Hierarchy level: 0=HQ, 1=Regional, 2=District, etc.
	IsActive       bool      `json:"is_active" gorm:"default:true"`
	Metadata       string    `json:"metadata,omitempty" gorm:"type:json"` // Additional data as JSON
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName specifies the table name for GORM
func (Branch) TableName() string {
	return "branches"
}

// BranchType defines branch types
type BranchType string

const (
	BranchTypeHeadquarters BranchType = "headquarters"
	BranchTypeRegional     BranchType = "regional"
	BranchTypeDistrict     BranchType = "district"
	BranchTypeWarehouse    BranchType = "warehouse"
	BranchTypeKitchen      BranchType = "kitchen"
)

// CreateBranchInput represents input for creating a branch
type CreateBranchInput struct {
	Code           string  `json:"code" validate:"required,min=2,max=20"`
	Name           string  `json:"name" validate:"required,min=3,max=100"`
	Address        string  `json:"address"`
	Phone          string  `json:"phone"`
	ParentBranchID *string `json:"parent_branch_id,omitempty"`
	ManagerID      *string `json:"manager_id,omitempty"`
}

// UpdateBranchInput represents input for updating a branch
type UpdateBranchInput struct {
	Name      *string `json:"name,omitempty" validate:"omitempty,min=3,max=100"`
	Address   *string `json:"address,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	ManagerID *string `json:"manager_id,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
}

// BranchFilter represents filters for querying branches
type BranchFilter struct {
	ParentBranchID *string
	ManagerID      *string
	Level          *int
	IsActive       *bool
	Search         *string // Search in code, name, address
}

// BranchWithChildren represents a branch with its child branches
type BranchWithChildren struct {
	Branch   *Branch               `json:"branch"`
	Children []*BranchWithChildren `json:"children,omitempty"`
}

// BranchHierarchy represents the complete branch hierarchy
type BranchHierarchy struct {
	TotalBranches int                   `json:"total_branches"`
	MaxLevel      int                   `json:"max_level"`
	Root          []*BranchWithChildren `json:"root"` // Top-level branches
}

// BranchStats represents statistics for a branch
type BranchStats struct {
	BranchID      string `json:"branch_id"`
	EmployeeCount int    `json:"employee_count"`
	ChildCount    int    `json:"child_count"`
	DescendantCount int  `json:"descendant_count"`
}
