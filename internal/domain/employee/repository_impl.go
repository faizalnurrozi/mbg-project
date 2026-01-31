package employee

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

func (r *repositoryImpl) Create(ctx context.Context, emp *Employee) error {
	return r.WithContext(ctx).Create(emp).Error
}

func (r *repositoryImpl) Update(ctx context.Context, emp *Employee) error {
	return r.WithContext(ctx).Save(emp).Error
}

func (r *repositoryImpl) Delete(ctx context.Context, id string) error {
	return r.WithContext(ctx).Delete(&Employee{}, "id = ?", id).Error
}

func (r *repositoryImpl) FindByID(ctx context.Context, id string) (*Employee, error) {
	var emp Employee
	if err := r.WithContext(ctx).Preload("Branch").Preload("User").First(&emp, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &emp, nil
}

func (r *repositoryImpl) FindByUserID(ctx context.Context, userID string) (*Employee, error) {
	var emp Employee
	if err := r.WithContext(ctx).Preload("Branch").Where("user_id = ?", userID).First(&emp).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &emp, nil
}

func (r *repositoryImpl) List(ctx context.Context, filter EmployeeFilter, params repository.PaginationParams) ([]*Employee, int64, error) {
	var emps []*Employee
	var total int64

	query := r.WithContext(ctx).Model(&Employee{}).Preload("Branch")
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.Position != nil {
		query = query.Where("position = ?", *filter.Position)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && *filter.Search != "" {
		s := "%" + *filter.Search + "%"
		query = query.Where("name LIKE ? OR phone LIKE ? OR email LIKE ?", s, s, s)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&emps).Error
	return emps, total, err
}
