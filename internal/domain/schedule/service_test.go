package schedule

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// MockRepository is a mock of the Repository interface
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateShift(ctx context.Context, shift *Shift) error {
	args := m.Called(ctx, shift)
	return args.Error(0)
}

func (m *MockRepository) UpdateShift(ctx context.Context, shift *Shift) error {
	args := m.Called(ctx, shift)
	return args.Error(0)
}

func (m *MockRepository) DeleteShift(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRepository) FindShiftByID(ctx context.Context, id string) (*Shift, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Shift), args.Error(1)
}

func (m *MockRepository) ListShifts(ctx context.Context, filter ShiftFilter, params repository.PaginationParams) ([]*Shift, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*Shift), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) CreateDistributionSchedule(ctx context.Context, sched *DistributionSchedule) error {
	args := m.Called(ctx, sched)
	return args.Error(0)
}

func (m *MockRepository) UpdateDistributionSchedule(ctx context.Context, sched *DistributionSchedule) error {
	args := m.Called(ctx, sched)
	return args.Error(0)
}

func (m *MockRepository) DeleteDistributionSchedule(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRepository) FindDistributionScheduleByID(ctx context.Context, id string) (*DistributionSchedule, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DistributionSchedule), args.Error(1)
}

func (m *MockRepository) ListDistributionSchedules(ctx context.Context, filter DistributionScheduleFilter, params repository.PaginationParams) ([]*DistributionSchedule, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*DistributionSchedule), args.Get(1).(int64), args.Error(2)
}

// BaseRepository methods
func (m *MockRepository) GetDB() *gorm.DB { return nil }
func (m *MockRepository) WithContext(ctx context.Context) *gorm.DB { return nil }
func (m *MockRepository) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestScheduleService(t *testing.T) {
	mockRepo := new(MockRepository)
	s := NewService(mockRepo, nil, nil)
	ctx := context.Background()

	t.Run("Create Shift Success", func(t *testing.T) {
		input := CreateShiftInput{
			EmployeeID: "emp-1",
			BranchID:   "branch-1",
			StartTime:  time.Now(),
			EndTime:    time.Now().Add(8 * time.Hour),
		}

		mockRepo.On("CreateShift", ctx, mock.AnythingOfType("*schedule.Shift")).Return(nil)

		shift, err := s.CreateShift(ctx, input)

		assert.NoError(t, err)
		assert.NotNil(t, shift)
		assert.Equal(t, ShiftScheduled, shift.Status)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Create Distribution Schedule Success", func(t *testing.T) {
		input := CreateDistributionScheduleInput{
			SchoolID:      "school-1",
			BranchID:      "branch-1",
			ScheduledDate: time.Now(),
			Recurrence:    RecurOnce,
		}
		userID := "user-1"

		mockRepo.On("CreateDistributionSchedule", ctx, mock.AnythingOfType("*schedule.DistributionSchedule")).Return(nil)

		sched, err := s.CreateDistributionSchedule(ctx, input, userID)

		assert.NoError(t, err)
		assert.NotNil(t, sched)
		assert.Equal(t, SchedPending, sched.Status)
		assert.Equal(t, userID, sched.CreatedBy)
		mockRepo.AssertExpectations(t)
	})
}
