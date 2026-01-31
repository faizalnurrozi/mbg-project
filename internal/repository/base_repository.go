package repository

import (
	"context"

	"gorm.io/gorm"
)

// BaseRepository defines common repository operations
type BaseRepository interface {
	// GetDB returns the database instance
	GetDB() *gorm.DB
	
	// WithContext returns a new DB instance with context
	WithContext(ctx context.Context) *gorm.DB
	
	// Transaction executes a function within a transaction
	Transaction(ctx context.Context, fn func(context.Context) error) error
}

// baseRepositoryImpl implements BaseRepository
type baseRepositoryImpl struct {
	db *gorm.DB
}

// NewBaseRepository creates a new base repository
func NewBaseRepository(db *gorm.DB) BaseRepository {
	return &baseRepositoryImpl{db: db}
}

// GetDB returns the database instance
func (r *baseRepositoryImpl) GetDB() *gorm.DB {
	return r.db
}

type contextKey string

const (
	txKey contextKey = "db_transaction"
)

// WithContext returns a new DB instance with context and checks for an active transaction
func (r *baseRepositoryImpl) WithContext(ctx context.Context) *gorm.DB {
	tx, ok := ctx.Value(txKey).(*gorm.DB)
	if ok {
		return tx.WithContext(ctx)
	}
	return r.db.WithContext(ctx)
}

// Transaction executes a function within a transaction and propagates it via context
func (r *baseRepositoryImpl) Transaction(ctx context.Context, fn func(context.Context) error) error {
	db := r.WithContext(ctx)
	// If already in transaction, GORM's Transaction will use SAVEPOINTs
	return db.Transaction(func(tx *gorm.DB) error {
		// If we're already in a transaction, db is already the tx.
		// Inject transaction into a new context
		txCtx := context.WithValue(ctx, txKey, tx)
		return fn(txCtx)
	})
}

// PaginationParams holds pagination parameters
type PaginationParams struct {
	Page     int
	PageSize int
	OrderBy  string
	SortDesc bool
}

// DefaultPagination returns default pagination params
func DefaultPagination() PaginationParams {
	return PaginationParams{
		Page:     1,
		PageSize: 10,
		OrderBy:  "created_at",
		SortDesc: true,
	}
}

// GetOffset calculates the offset for pagination
func (p PaginationParams) GetOffset() int {
	return (p.Page - 1) * p.PageSize
}

// GetOrder returns the ORDER BY clause
func (p PaginationParams) GetOrder() string {
	if p.SortDesc {
		return p.OrderBy + " DESC"
	}
	return p.OrderBy + " ASC"
}

// ApplyPagination applies pagination to a query
func ApplyPagination(db *gorm.DB, params PaginationParams) *gorm.DB {
	return db.
		Offset(params.GetOffset()).
		Limit(params.PageSize).
		Order(params.GetOrder())
}
