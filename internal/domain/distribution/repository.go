package distribution

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for distribution data access
type Repository interface {
	repository.BaseRepository

	// School operations
	CreateSchool(ctx context.Context, school *School) error
	UpdateSchool(ctx context.Context, school *School) error
	FindSchoolByID(ctx context.Context, id string) (*School, error)
	FindSchoolByNPSN(ctx context.Context, npsn string) (*School, error)
	ListSchools(ctx context.Context, filter SchoolFilter, params repository.PaginationParams) ([]*School, int64, error)

	// Distribution Order operations
	CreateDistributionOrder(ctx context.Context, order *DistributionOrder) error
	UpdateDistributionOrder(ctx context.Context, order *DistributionOrder) error
	FindDistributionOrderByID(ctx context.Context, id string) (*DistributionOrder, error)
	FindDistributionOrderByNumber(ctx context.Context, number string) (*DistributionOrder, error)
	ListDistributionOrders(ctx context.Context, filter DistributionFilter, params repository.PaginationParams) ([]*DistributionOrder, int64, error)
}
