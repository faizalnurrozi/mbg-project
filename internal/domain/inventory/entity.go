package inventory

import (
	"time"
)

// Category represents a hierarchical category for items
type Category struct {
	ID          string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name        string     `json:"name" gorm:"type:varchar(100);not null"`
	Description string     `json:"description" gorm:"type:text"`
	ParentID    *string    `json:"parent_id,omitempty" gorm:"type:varchar(36);index"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// Item represents a product or inventory item
type Item struct {
	ID          string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	SKU         string     `json:"sku" gorm:"uniqueIndex;type:varchar(50);not null"`
	Name        string     `json:"name" gorm:"type:varchar(255);not null"`
	Description string     `json:"description" gorm:"type:text"`
	UOM         string     `json:"uom" gorm:"type:varchar(20);not null"` // Unit of Measure
	CategoryID  *string    `json:"category_id,omitempty" gorm:"type:varchar(36);index"`
	IsActive    bool       `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// Stock represents current stock level for an item in a specific branch
type Stock struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	ItemID    string    `json:"item_id" gorm:"type:varchar(36);uniqueIndex:idx_item_branch;not null"`
	BranchID  string    `json:"branch_id" gorm:"type:varchar(36);uniqueIndex:idx_item_branch;index;not null"`
	Quantity  float64   `json:"quantity" gorm:"type:decimal(15,2);default:0"`
	MinStock  float64   `json:"min_stock" gorm:"type:decimal(15,2);default:0"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	
	// Relations
	Item      *Item     `json:"item,omitempty" gorm:"foreignKey:ItemID"`
}

// MovementType defines the type of stock movement
type MovementType string

const (
	MovementTypeIn         MovementType = "IN"
	MovementTypeOut        MovementType = "OUT"
	MovementTypeTransfer   MovementType = "TRANSFER"
	MovementTypeAdjustment MovementType = "ADJUSTMENT"
)

// StockMovement records every change in stock
type StockMovement struct {
	ID               string       `json:"id" gorm:"primaryKey;type:varchar(36)"`
	ItemID           string       `json:"item_id" gorm:"type:varchar(36);index;not null"`
	SourceBranchID   *string      `json:"source_branch_id,omitempty" gorm:"type:varchar(36)"`
	DestBranchID     *string      `json:"dest_branch_id,omitempty" gorm:"type:varchar(36)"`
	Type             MovementType `json:"type" gorm:"type:varchar(20);not null"`
	Quantity         float64      `json:"quantity" gorm:"type:decimal(15,2);not null"`
	PreviousQuantity float64      `json:"previous_quantity" gorm:"type:decimal(15,2);not null"`
	ReferenceID      string       `json:"reference_id,omitempty" gorm:"type:varchar(50)"`
	Notes            string       `json:"notes,omitempty" gorm:"type:text"`
	UserID           string       `json:"user_id,omitempty" gorm:"type:varchar(36)"`
	CreatedAt        time.Time    `json:"created_at" gorm:"autoCreateTime"`
}

// DTOs for API requests

type CreateCategoryInput struct {
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description string  `json:"description"`
	ParentID    *string `json:"parent_id,omitempty"`
}

type CreateItemInput struct {
	SKU         string  `json:"sku" validate:"required,min=2,max=50"`
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	Description string  `json:"description"`
	UOM         string  `json:"uom" validate:"required"`
	CategoryID  *string `json:"category_id,omitempty"`
}

type RecordMovementInput struct {
	ItemID         string       `json:"item_id" validate:"required"`
	SourceBranchID *string      `json:"source_branch_id"`
	DestBranchID   *string      `json:"dest_branch_id"`
	Type           MovementType `json:"type" validate:"required,oneof=IN OUT TRANSFER ADJUSTMENT"`
	Quantity       float64      `json:"quantity" validate:"required,gt=0"`
	ReferenceID    string       `json:"reference_id"`
	Notes          string       `json:"notes"`
}
