package source

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for supplier and procurement data access
type Repository interface {
	repository.BaseRepository

	// Supplier operations
	CreateSupplier(ctx context.Context, supplier *Supplier) error
	UpdateSupplier(ctx context.Context, supplier *Supplier) error
	DeleteSupplier(ctx context.Context, id string) error
	FindSupplierByID(ctx context.Context, id string) (*Supplier, error)
	ListSuppliers(ctx context.Context, filter SupplierFilter, params repository.PaginationParams) ([]*Supplier, int64, error)

	// Procurement Order operations
	CreateProcurementOrder(ctx context.Context, order *ProcurementOrder) error
	UpdateProcurementOrder(ctx context.Context, order *ProcurementOrder) error
	FindProcurementOrderByID(ctx context.Context, id string) (*ProcurementOrder, error)
	FindProcurementOrderByNumber(ctx context.Context, number string) (*ProcurementOrder, error)
	ListProcurementOrders(ctx context.Context, filter ProcurementFilter, params repository.PaginationParams) ([]*ProcurementOrder, int64, error)
}

// ProcurementFilter for querying orders
type ProcurementFilter struct {
	SupplierID *string
	BranchID   *string
	Status     *ProcurementStatus
	StartDate  *string
	EndDate    *string
}
