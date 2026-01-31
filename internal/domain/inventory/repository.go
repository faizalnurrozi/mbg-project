package inventory

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for inventory and stock management
type Repository interface {
	repository.BaseRepository

	// Item operations
	CreateItem(ctx context.Context, item *Item) error
	UpdateItem(ctx context.Context, item *Item) error
	FindItemByID(ctx context.Context, id string) (*Item, error)
	FindItemBySKU(ctx context.Context, sku string) (*Item, error)
	ListItems(ctx context.Context, filter ItemFilter, params repository.PaginationParams) ([]*Item, int64, error)

	// Category operations
	CreateCategory(ctx context.Context, category *Category) error
	FindCategoryByID(ctx context.Context, id string) (*Category, error)
	ListCategories(ctx context.Context) ([]*Category, error)

	// Stock operations
	GetStock(ctx context.Context, itemID, branchID string) (*Stock, error)
	UpdateStock(ctx context.Context, stock *Stock) error
	CreateStock(ctx context.Context, stock *Stock) error
	ListStock(ctx context.Context, branchID string, params repository.PaginationParams) ([]*Stock, int64, error)

	// Movement operations
	CreateMovement(ctx context.Context, movement *StockMovement) error
	ListMovements(ctx context.Context, itemID, branchID string, params repository.PaginationParams) ([]*StockMovement, int64, error)
}

// ItemFilter for querying items
type ItemFilter struct {
	CategoryID *string
	IsActive   *bool
	Search     *string
}
