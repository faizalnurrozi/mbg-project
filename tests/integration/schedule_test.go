package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/schedule"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
	"github.com/faizalnurrozi/mbg-project/pkg/testutil"
)

type ScheduleIntegrationSuite struct {
	suite.Suite
	db      *gorm.DB
	service schedule.Service
}

func (s *ScheduleIntegrationSuite) SetupSuite() {
	db, _, err := testutil.SetupTestDBWithName("schedule-db")
	s.Require().NoError(err)
	s.db = db

	err = testutil.MigrateSchemas(db, &schedule.Shift{}, &schedule.DistributionSchedule{})
	s.Require().NoError(err)

	log := logger.NewDefaultLogger()
	repo := schedule.NewRepository(db)
	s.service = schedule.NewService(repo, nil, log)
}

func (s *ScheduleIntegrationSuite) TestShiftCRUD() {
	ctx := context.Background()

	// 1. Create Shift
	input := schedule.CreateShiftInput{
		EmployeeID: "EMP-001",
		BranchID:   "BRANCH-001",
		StartTime:  time.Now(),
		EndTime:    time.Now().Add(8 * time.Hour),
		Notes:      "Morning shift",
	}
	shift, err := s.service.CreateShift(ctx, input)
	s.Require().NoError(err)
	s.NotEmpty(shift.ID)

	// 2. Get Shift
	retrieved, err := s.service.GetShift(ctx, shift.ID)
	s.Require().NoError(err)
	s.Equal(shift.ID, retrieved.ID)

	// 3. Update Shift
	notes := "Updated notes"
	updateInput := schedule.UpdateShiftInput{
		Notes: &notes,
	}
	updated, err := s.service.UpdateShift(ctx, shift.ID, updateInput)
	s.Require().NoError(err)
	s.Equal(notes, updated.Notes)

	// 4. List Shifts
	shifts, total, err := s.service.ListShifts(ctx, schedule.ShiftFilter{}, 1, 10)
	s.Require().NoError(err)
	s.True(total >= 1)
	s.NotEmpty(shifts)

	// 5. Delete Shift
	err = s.service.DeleteShift(ctx, shift.ID)
	s.Require().NoError(err)

	_, err = s.service.GetShift(ctx, shift.ID)
	s.Error(err)
}

func (s *ScheduleIntegrationSuite) TestDistributionSchedule() {
	ctx := context.Background()
	userID := "user-admin"

	// 1. Create Distribution Schedule
	input := schedule.CreateDistributionScheduleInput{
		SchoolID:      "SCH-001",
		BranchID:      "BRANCH-001",
		ScheduledDate: time.Now().Add(24 * time.Hour),
		Recurrence:    schedule.RecurWeekly,
		Notes:         "Weekly food distribution",
	}
	sched, err := s.service.CreateDistributionSchedule(ctx, input, userID)
	s.Require().NoError(err)
	s.NotEmpty(sched.ID)

	// 2. Get Schedule
	retrieved, err := s.service.GetDistributionSchedule(ctx, sched.ID)
	s.Require().NoError(err)
	s.Equal(sched.ID, retrieved.ID)

	// 3. Update Status
	err = s.service.UpdateDistributionStatus(ctx, sched.ID, schedule.SchedProcessed)
	s.Require().NoError(err)

	updated, err := s.service.GetDistributionSchedule(ctx, sched.ID)
	s.Require().NoError(err)
	s.Equal(schedule.SchedProcessed, updated.Status)
}

func TestScheduleIntegration(t *testing.T) {
	suite.Run(t, new(ScheduleIntegrationSuite))
}
