package distribution

import (
	"context"

	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

type repositoryImpl struct {
	repository.BaseRepository
}

func NewRepository(db *gorm.DB) Repository {
	return &repositoryImpl{
		BaseRepository: repository.NewBaseRepository(db),
	}
}

// School operations
func (r *repositoryImpl) CreateSchool(ctx context.Context, school *School) error {
	return r.WithContext(ctx).Create(school).Error
}

func (r *repositoryImpl) UpdateSchool(ctx context.Context, school *School) error {
	return r.WithContext(ctx).Save(school).Error
}

func (r *repositoryImpl) FindSchoolByID(ctx context.Context, id string) (*School, error) {
	var school School
	if err := r.WithContext(ctx).First(&school, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &school, nil
}

func (r *repositoryImpl) FindSchoolByNPSN(ctx context.Context, npsn string) (*School, error) {
	var school School
	if err := r.WithContext(ctx).Where("npsn = ?", npsn).First(&school).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &school, nil
}

func (r *repositoryImpl) ListSchools(ctx context.Context, filter SchoolFilter, params repository.PaginationParams) ([]*School, int64, error) {
	var schools []*School
	var total int64

	query := r.WithContext(ctx).Model(&School{})
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && *filter.Search != "" {
		s := "%" + *filter.Search + "%"
		query = query.Where("name LIKE ? OR npsn LIKE ? OR contact_person LIKE ?", s, s, s)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&schools).Error
	return schools, total, err
}

// Distribution Order operations
func (r *repositoryImpl) CreateDistributionOrder(ctx context.Context, order *DistributionOrder) error {
	return r.WithContext(ctx).Create(order).Error
}

func (r *repositoryImpl) UpdateDistributionOrder(ctx context.Context, order *DistributionOrder) error {
	return r.WithContext(ctx).Save(order).Error
}

func (r *repositoryImpl) FindDistributionOrderByID(ctx context.Context, id string) (*DistributionOrder, error) {
	var order DistributionOrder
	if err := r.WithContext(ctx).Preload("Items").Preload("School").First(&order, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *repositoryImpl) FindDistributionOrderByNumber(ctx context.Context, number string) (*DistributionOrder, error) {
	var order DistributionOrder
	if err := r.WithContext(ctx).Preload("Items").Where("order_number = ?", number).First(&order).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *repositoryImpl) ListDistributionOrders(ctx context.Context, filter DistributionFilter, params repository.PaginationParams) ([]*DistributionOrder, int64, error) {
	var orders []*DistributionOrder
	var total int64

	query := r.WithContext(ctx).Model(&DistributionOrder{}).Preload("School")
	if filter.SchoolID != nil {
		query = query.Where("school_id = ?", *filter.SchoolID)
	}
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&orders).Error
	return orders, total, err
}
