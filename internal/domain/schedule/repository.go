package schedule

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for shift and schedule data access
type Repository interface {
	repository.BaseRepository

	// Shift operations
	CreateShift(ctx context.Context, shift *Shift) error
	UpdateShift(ctx context.Context, shift *Shift) error
	DeleteShift(ctx context.Context, id string) error
	FindShiftByID(ctx context.Context, id string) (*Shift, error)
	ListShifts(ctx context.Context, filter ShiftFilter, params repository.PaginationParams) ([]*Shift, int64, error)

	// Distribution Schedule operations
	CreateDistributionSchedule(ctx context.Context, sched *DistributionSchedule) error
	UpdateDistributionSchedule(ctx context.Context, sched *DistributionSchedule) error
	DeleteDistributionSchedule(ctx context.Context, id string) error
	FindDistributionScheduleByID(ctx context.Context, id string) (*DistributionSchedule, error)
	ListDistributionSchedules(ctx context.Context, filter DistributionScheduleFilter, params repository.PaginationParams) ([]*DistributionSchedule, int64, error)
}
