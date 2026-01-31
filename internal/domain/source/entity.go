package source

import (
	"time"
)

// Supplier represents a vendor
type Supplier struct {
	ID            string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name          string    `json:"name" gorm:"type:varchar(100);not null"`
	ContactPerson string    `json:"contact_person" gorm:"type:varchar(100)"`
	Email         string    `json:"email" gorm:"type:varchar(100)"`
	Phone         string    `json:"phone" gorm:"type:varchar(20)"`
	Address       string    `json:"address" gorm:"type:text"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type ProcurementStatus string

const (
	StatusPending   ProcurementStatus = "PENDING"
	StatusOrdered   ProcurementStatus = "ORDERED"
	StatusReceived  ProcurementStatus = "RECEIVED"
	StatusCancelled ProcurementStatus = "CANCELLED"
)

// ProcurementOrder represents a purchase from a supplier
type ProcurementOrder struct {
	ID           string            `json:"id" gorm:"primaryKey;type:varchar(36)"`
	OrderNumber  string            `json:"order_number" gorm:"uniqueIndex;type:varchar(50);not null"`
	SupplierID   string            `json:"supplier_id" gorm:"type:varchar(36);not null"`
	BranchID     string            `json:"branch_id" gorm:"type:varchar(36);not null"`
	Status       ProcurementStatus `json:"status" gorm:"type:varchar(20);default:'PENDING'"`
	OrderDate    time.Time         `json:"order_date" gorm:"type:date;not null"`
	ExpectedDate *time.Time        `json:"expected_date,omitempty" gorm:"type:date"`
	ReceivedDate *time.Time        `json:"received_date,omitempty"`
	TotalAmount  float64           `json:"total_amount" gorm:"type:decimal(15,2);default:0"`
	Notes        string            `json:"notes" gorm:"type:text"`
	CreatedBy    string            `json:"created_by" gorm:"type:varchar(36)"`
	CreatedAt    time.Time         `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time         `json:"updated_at" gorm:"autoUpdateTime"`

	// Associations
	Supplier *Supplier              `json:"supplier,omitempty" gorm:"foreignKey:SupplierID"`
	Items    []ProcurementOrderItem `json:"items,omitempty" gorm:"foreignKey:OrderID"`
}

// ProcurementOrderItem represents an item in an order
type ProcurementOrderItem struct {
	ID               string  `json:"id" gorm:"primaryKey;type:varchar(36)"`
	OrderID          string  `json:"order_id" gorm:"type:varchar(36);not null"`
	ItemID           string  `json:"item_id" gorm:"type:varchar(36);not null"`
	Quantity         float64 `json:"quantity" gorm:"type:decimal(15,2);not null"`
	UnitPrice        float64 `json:"unit_price" gorm:"type:decimal(15,2);not null"`
	TotalPrice       float64 `json:"total_price" gorm:"type:decimal(15,2);not null"`
	ReceivedQuantity float64 `json:"received_quantity" gorm:"type:decimal(15,2);default:0"`
}

// DTOs

type CreateSupplierInput struct {
	Name          string `json:"name" validate:"required,min=2,max=100"`
	ContactPerson string `json:"contact_person"`
	Email         string `json:"email" validate:"omitempty,email"`
	Phone         string `json:"phone"`
	Address       string `json:"address"`
}

type CreateProcurementOrderInput struct {
	SupplierID   string                     `json:"supplier_id" validate:"required"`
	BranchID     string                     `json:"branch_id" validate:"required"`
	OrderDate    time.Time                  `json:"order_date" validate:"required"`
	ExpectedDate *time.Time                 `json:"expected_date"`
	Notes        string                     `json:"notes"`
	Items        []ProcurementOrderItemInput `json:"items" validate:"required,dive"`
}

type ProcurementOrderItemInput struct {
	ItemID    string  `json:"item_id" validate:"required"`
	Quantity  float64 `json:"quantity" validate:"required,gt=0"`
	UnitPrice float64 `json:"unit_price" validate:"required,gt=0"`
}

type SupplierFilter struct {
	Search   *string
	IsActive *bool
}
