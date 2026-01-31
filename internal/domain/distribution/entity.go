package distribution

import (
	"time"
)

// School represents a destination for shipments
type School struct {
	ID            string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	BranchID      string    `json:"branch_id" gorm:"type:varchar(36);not null;index"`
	Name          string    `json:"name" gorm:"type:varchar(150);not null"`
	NPSN          string    `json:"npsn" gorm:"uniqueIndex;type:varchar(20)"`
	ContactPerson string    `json:"contact_person" gorm:"type:varchar(100)"`
	Phone         string    `json:"phone" gorm:"type:varchar(20)"`
	Email         string    `json:"email" gorm:"type:varchar(100)"`
	Address       string    `json:"address" gorm:"type:text"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type DistributionStatus string

const (
	StatusPending   DistributionStatus = "PENDING"
	StatusShipped   DistributionStatus = "SHIPPED"
	StatusDelivered DistributionStatus = "DELIVERED"
	StatusReturned  DistributionStatus = "RETURNED"
	StatusCancelled DistributionStatus = "CANCELLED"
)

// DistributionOrder represents a shipment to a school
type DistributionOrder struct {
	ID            string             `json:"id" gorm:"primaryKey;type:varchar(36)"`
	OrderNumber   string             `json:"order_number" gorm:"uniqueIndex;type:varchar(50);not null"`
	SchoolID      string             `json:"school_id" gorm:"type:varchar(36);not null"`
	BranchID      string             `json:"branch_id" gorm:"type:varchar(36);not null"`
	Status        DistributionStatus `json:"status" gorm:"type:varchar(20);default:'PENDING'"`
	OrderDate     time.Time          `json:"order_date" gorm:"type:date;not null"`
	ShippedDate   *time.Time         `json:"shipped_date,omitempty"`
	DeliveredDate *time.Time         `json:"delivered_date,omitempty"`
	Notes         string             `json:"notes" gorm:"type:text"`
	CreatedBy     string             `json:"created_by" gorm:"type:varchar(36)"`
	CreatedAt     time.Time          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time          `json:"updated_at" gorm:"autoUpdateTime"`

	// Associations
	School *School                 `json:"school,omitempty" gorm:"foreignKey:SchoolID"`
	Items  []DistributionOrderItem `json:"items,omitempty" gorm:"foreignKey:OrderID"`
}

// DistributionOrderItem represents an item in a shipment
type DistributionOrderItem struct {
	ID                string  `json:"id" gorm:"primaryKey;type:varchar(36)"`
	OrderID           string  `json:"order_id" gorm:"type:varchar(36);not null"`
	ItemID            string  `json:"item_id" gorm:"type:varchar(36);not null"`
	Quantity          float64 `json:"quantity" gorm:"type:decimal(15,2);not null"`
	DeliveredQuantity float64 `json:"delivered_quantity" gorm:"type:decimal(15,2);default:0"`
}

// DTOs

type CreateSchoolInput struct {
	Name          string `json:"name" validate:"required,min=2,max=150"`
	NPSN          string `json:"npsn" validate:"required"`
	ContactPerson string `json:"contact_person"`
	Phone         string `json:"phone"`
	Email         string `json:"email" validate:"omitempty,email"`
	Address       string `json:"address"`
}

type CreateDistributionOrderInput struct {
	SchoolID  string                      `json:"school_id" validate:"required"`
	BranchID  string                      `json:"branch_id" validate:"required"`
	OrderDate time.Time                   `json:"order_date" validate:"required"`
	Notes     string                      `json:"notes"`
	Items     []DistributionOrderItemInput `json:"items" validate:"required,dive"`
}

type DistributionOrderItemInput struct {
	ItemID   string  `json:"item_id" validate:"required"`
	Quantity float64 `json:"quantity" validate:"required,gt=0"`
}

type SchoolFilter struct {
	Search   *string
	IsActive *bool
}

type DistributionFilter struct {
	SchoolID *string
	BranchID *string
	Status   *DistributionStatus
}
