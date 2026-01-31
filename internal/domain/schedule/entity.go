package schedule

import (
	"time"

	"github.com/faizalnurrozi/mbg-project/internal/domain/employee"
	"github.com/faizalnurrozi/mbg-project/internal/domain/distribution"
)

type ShiftStatus string

const (
	ShiftScheduled ShiftStatus = "SCHEDULED"
	ShiftOngoing   ShiftStatus = "ONGOING"
	ShiftCompleted ShiftStatus = "COMPLETED"
	ShiftCancelled ShiftStatus = "CANCELLED"
	ShiftAbsent    ShiftStatus = "ABSENT"
)

// Shift represents an employee work shift
type Shift struct {
	ID         string      `json:"id" gorm:"primaryKey;type:varchar(36)"`
	EmployeeID string      `json:"employee_id" gorm:"type:varchar(36);not null"`
	BranchID   string      `json:"branch_id" gorm:"type:varchar(36);not null"`
	StartTime  time.Time   `json:"start_time" gorm:"not null"`
	EndTime    time.Time   `json:"end_time" gorm:"not null"`
	Status     ShiftStatus `json:"status" gorm:"type:varchar(20);default:'SCHEDULED'"`
	Notes      string      `json:"notes" gorm:"type:text"`
	CreatedAt  time.Time   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time   `json:"updated_at" gorm:"autoUpdateTime"`

	// Associations
	Employee *employee.Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
}

type ScheduleStatus string
type Recurrence string

const (
	SchedPending   ScheduleStatus = "PENDING"
	SchedProcessed ScheduleStatus = "PROCESSED"
	SchedCancelled ScheduleStatus = "CANCELLED"

	RecurOnce    Recurrence = "ONCE"
	RecurWeekly  Recurrence = "WEEKLY"
	RecurMonthly Recurrence = "MONTHLY"
)

// DistributionSchedule represents a plan for a school delivery
type DistributionSchedule struct {
	ID            string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	SchoolID      string         `json:"school_id" gorm:"type:varchar(36);not null"`
	BranchID      string         `json:"branch_id" gorm:"type:varchar(36);not null"`
	ScheduledDate time.Time      `json:"scheduled_date" gorm:"type:date;not null"`
	Status        ScheduleStatus `json:"status" gorm:"type:varchar(20);default:'PENDING'"`
	Recurrence    Recurrence     `json:"recurrence" gorm:"type:varchar(20);default:'ONCE'"`
	Notes         string         `json:"notes" gorm:"type:text"`
	CreatedBy     string         `json:"created_by" gorm:"type:varchar(36)"`
	CreatedAt     time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time      `json:"updated_at" gorm:"autoUpdateTime"`

	// Associations
	School *distribution.School `json:"school,omitempty" gorm:"foreignKey:SchoolID"`
}

// DTOs

type CreateShiftInput struct {
	EmployeeID string      `json:"employee_id" validate:"required"`
	BranchID   string      `json:"branch_id" validate:"required"`
	StartTime  time.Time   `json:"start_time" validate:"required"`
	EndTime    time.Time   `json:"end_time" validate:"required,gtfield=StartTime"`
	Notes      string      `json:"notes"`
}

type UpdateShiftInput struct {
	StartTime *time.Time   `json:"start_time"`
	EndTime   *time.Time   `json:"end_time"`
	Status    *ShiftStatus `json:"status"`
	Notes     *string      `json:"notes"`
}

type CreateDistributionScheduleInput struct {
	SchoolID      string     `json:"school_id" validate:"required"`
	BranchID      string     `json:"branch_id" validate:"required"`
	ScheduledDate time.Time  `json:"scheduled_date" validate:"required"`
	Recurrence    Recurrence `json:"recurrence" validate:"omitempty,oneof=ONCE WEEKLY MONTHLY"`
	Notes         string     `json:"notes"`
}

type ShiftFilter struct {
	EmployeeID *string
	BranchID   *string
	Status     *ShiftStatus
	StartDate  *time.Time
	EndDate    *time.Time
}

type DistributionScheduleFilter struct {
	SchoolID  *string
	BranchID  *string
	Status    *ScheduleStatus
	StartDate *time.Time
	EndDate   *time.Time
}
