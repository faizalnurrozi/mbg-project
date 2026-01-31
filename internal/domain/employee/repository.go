package employee

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for employee data access
type Repository interface {
	repository.BaseRepository

	Create(ctx context.Context, emp *Employee) error
	Update(ctx context.Context, emp *Employee) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*Employee, error)
	FindByUserID(ctx context.Context, userID string) (*Employee, error)
	List(ctx context.Context, filter EmployeeFilter, params repository.PaginationParams) ([]*Employee, int64, error)
}
