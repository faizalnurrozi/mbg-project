package schedule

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

// Shift operations implementation
func (r *repositoryImpl) CreateShift(ctx context.Context, shift *Shift) error {
	return r.WithContext(ctx).Create(shift).Error
}

func (r *repositoryImpl) UpdateShift(ctx context.Context, shift *Shift) error {
	return r.WithContext(ctx).Save(shift).Error
}

func (r *repositoryImpl) DeleteShift(ctx context.Context, id string) error {
	return r.WithContext(ctx).Delete(&Shift{}, "id = ?", id).Error
}

func (r *repositoryImpl) FindShiftByID(ctx context.Context, id string) (*Shift, error) {
	var shift Shift
	if err := r.WithContext(ctx).Preload("Employee").First(&shift, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &shift, nil
}

func (r *repositoryImpl) ListShifts(ctx context.Context, filter ShiftFilter, params repository.PaginationParams) ([]*Shift, int64, error) {
	var shifts []*Shift
	var total int64

	query := r.WithContext(ctx).Model(&Shift{}).Preload("Employee")
	if filter.EmployeeID != nil {
		query = query.Where("employee_id = ?", *filter.EmployeeID)
	}
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.StartDate != nil {
		query = query.Where("start_time >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("start_time <= ?", *filter.EndDate)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&shifts).Error
	return shifts, total, err
}

// Distribution Schedule operations implementation
func (r *repositoryImpl) CreateDistributionSchedule(ctx context.Context, sched *DistributionSchedule) error {
	return r.WithContext(ctx).Create(sched).Error
}

func (r *repositoryImpl) UpdateDistributionSchedule(ctx context.Context, sched *DistributionSchedule) error {
	return r.WithContext(ctx).Save(sched).Error
}

func (r *repositoryImpl) DeleteDistributionSchedule(ctx context.Context, id string) error {
	return r.WithContext(ctx).Delete(&DistributionSchedule{}, "id = ?", id).Error
}

func (r *repositoryImpl) FindDistributionScheduleByID(ctx context.Context, id string) (*DistributionSchedule, error) {
	var sched DistributionSchedule
	if err := r.WithContext(ctx).Preload("School").First(&sched, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &sched, nil
}

func (r *repositoryImpl) ListDistributionSchedules(ctx context.Context, filter DistributionScheduleFilter, params repository.PaginationParams) ([]*DistributionSchedule, int64, error) {
	var schedules []*DistributionSchedule
	var total int64

	query := r.WithContext(ctx).Model(&DistributionSchedule{}).Preload("School")
	if filter.SchoolID != nil {
		query = query.Where("school_id = ?", *filter.SchoolID)
	}
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.StartDate != nil {
		query = query.Where("scheduled_date >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("scheduled_date <= ?", *filter.EndDate)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&schedules).Error
	return schedules, total, err
}
