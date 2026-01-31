package schedule

import (
	"context"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Service defines the interface for schedule management
type Service interface {
	// Shift operations
	CreateShift(ctx context.Context, input CreateShiftInput) (*Shift, error)
	GetShift(ctx context.Context, id string) (*Shift, error)
	ListShifts(ctx context.Context, filter ShiftFilter, page, pageSize int) ([]*Shift, int64, error)
	UpdateShift(ctx context.Context, id string, input UpdateShiftInput) (*Shift, error)
	DeleteShift(ctx context.Context, id string) error

	// Distribution Schedule operations
	CreateDistributionSchedule(ctx context.Context, input CreateDistributionScheduleInput, userID string) (*DistributionSchedule, error)
	GetDistributionSchedule(ctx context.Context, id string) (*DistributionSchedule, error)
	ListDistributionSchedules(ctx context.Context, filter DistributionScheduleFilter, page, pageSize int) ([]*DistributionSchedule, int64, error)
	UpdateDistributionStatus(ctx context.Context, id string, status ScheduleStatus) error
}

type serviceImpl struct {
	repo   Repository
	cache  *cache.Cache
	logger logger.Logger
}

func NewService(repo Repository, cache *cache.Cache, logger logger.Logger) Service {
	return &serviceImpl{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

func (s *serviceImpl) CreateShift(ctx context.Context, input CreateShiftInput) (*Shift, error) {
	shift := &Shift{
		ID:         uuid.New().String(),
		EmployeeID: input.EmployeeID,
		BranchID:   input.BranchID,
		StartTime:  input.StartTime,
		EndTime:    input.EndTime,
		Status:     ShiftScheduled,
		Notes:      input.Notes,
	}
	if err := s.repo.CreateShift(ctx, shift); err != nil {
		return nil, common.InternalError("failed to create shift", err)
	}
	return shift, nil
}

func (s *serviceImpl) GetShift(ctx context.Context, id string) (*Shift, error) {
	shift, err := s.repo.FindShiftByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("shift", id)
		}
		return nil, err
	}
	return shift, nil
}

func (s *serviceImpl) ListShifts(ctx context.Context, filter ShiftFilter, page, pageSize int) ([]*Shift, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 { params.Page = page }
	if pageSize > 0 { params.PageSize = pageSize }
	return s.repo.ListShifts(ctx, filter, params)
}

func (s *serviceImpl) UpdateShift(ctx context.Context, id string, input UpdateShiftInput) (*Shift, error) {
	shift, err := s.repo.FindShiftByID(ctx, id)
	if err != nil { return nil, err }

	if input.StartTime != nil { shift.StartTime = *input.StartTime }
	if input.EndTime != nil { shift.EndTime = *input.EndTime }
	if input.Status != nil { shift.Status = *input.Status }
	if input.Notes != nil { shift.Notes = *input.Notes }

	if err := s.repo.UpdateShift(ctx, shift); err != nil {
		return nil, common.InternalError("failed to update shift", err)
	}
	return shift, nil
}

func (s *serviceImpl) DeleteShift(ctx context.Context, id string) error {
	return s.repo.DeleteShift(ctx, id)
}

func (s *serviceImpl) CreateDistributionSchedule(ctx context.Context, input CreateDistributionScheduleInput, userID string) (*DistributionSchedule, error) {
	sched := &DistributionSchedule{
		ID:            uuid.New().String(),
		SchoolID:      input.SchoolID,
		BranchID:      input.BranchID,
		ScheduledDate: input.ScheduledDate,
		Recurrence:    input.Recurrence,
		Status:        SchedPending,
		Notes:         input.Notes,
		CreatedBy:     userID,
	}
	if sched.Recurrence == "" { sched.Recurrence = RecurOnce }

	if err := s.repo.CreateDistributionSchedule(ctx, sched); err != nil {
		return nil, common.InternalError("failed to create distribution schedule", err)
	}
	return sched, nil
}

func (s *serviceImpl) GetDistributionSchedule(ctx context.Context, id string) (*DistributionSchedule, error) {
	sched, err := s.repo.FindDistributionScheduleByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("distribution schedule", id)
		}
		return nil, err
	}
	return sched, nil
}

func (s *serviceImpl) ListDistributionSchedules(ctx context.Context, filter DistributionScheduleFilter, page, pageSize int) ([]*DistributionSchedule, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 { params.Page = page }
	if pageSize > 0 { params.PageSize = pageSize }
	return s.repo.ListDistributionSchedules(ctx, filter, params)
}

func (s *serviceImpl) UpdateDistributionStatus(ctx context.Context, id string, status ScheduleStatus) error {
	sched, err := s.repo.FindDistributionScheduleByID(ctx, id)
	if err != nil { return err }
	sched.Status = status
	return s.repo.UpdateDistributionSchedule(ctx, sched)
}
