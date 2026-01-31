package employee

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// MockRepository is a mock of the Repository interface
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Create(ctx context.Context, emp *Employee) error {
	args := m.Called(ctx, emp)
	return args.Error(0)
}

func (m *MockRepository) Update(ctx context.Context, emp *Employee) error {
	args := m.Called(ctx, emp)
	return args.Error(0)
}

func (m *MockRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRepository) FindByID(ctx context.Context, id string) (*Employee, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Employee), args.Error(1)
}

func (m *MockRepository) FindByUserID(ctx context.Context, userID string) (*Employee, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Employee), args.Error(1)
}

func (m *MockRepository) List(ctx context.Context, filter EmployeeFilter, params repository.PaginationParams) ([]*Employee, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*Employee), args.Get(1).(int64), args.Error(2)
}

// BaseRepository methods
func (m *MockRepository) GetDB() *gorm.DB { return nil }
func (m *MockRepository) WithContext(ctx context.Context) *gorm.DB { return nil }
func (m *MockRepository) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestEmployeeService(t *testing.T) {
	mockRepo := new(MockRepository)
	s := NewService(mockRepo, nil, nil)
	ctx := context.Background()

	t.Run("Create Employee Success", func(t *testing.T) {
		input := CreateEmployeeInput{
			Name:     "John Doe",
			Position: "Manager",
			BranchID: "branch-1",
		}

		mockRepo.On("Create", ctx, mock.AnythingOfType("*employee.Employee")).Return(nil)

		emp, err := s.CreateEmployee(ctx, input)

		assert.NoError(t, err)
		assert.NotNil(t, emp)
		assert.Equal(t, input.Name, emp.Name)
		assert.True(t, emp.IsActive)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Get Employee Success", func(t *testing.T) {
		empID := "emp-1"
		expectedEmp := &Employee{ID: empID, Name: "John Doe"}
		mockRepo.On("FindByID", ctx, empID).Return(expectedEmp, nil)

		emp, err := s.GetEmployee(ctx, empID)

		assert.NoError(t, err)
		assert.Equal(t, expectedEmp, emp)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Update Employee Success", func(t *testing.T) {
		empID := "emp-1"
		existingEmp := &Employee{ID: empID, Name: "John Doe", IsActive: true}
		newName := "Jane Doe"
		input := UpdateEmployeeInput{
			Name: &newName,
		}

		mockRepo.On("FindByID", ctx, empID).Return(existingEmp, nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*employee.Employee")).Return(nil)

		emp, err := s.UpdateEmployee(ctx, empID, input)

		assert.NoError(t, err)
		assert.Equal(t, newName, emp.Name)
		mockRepo.AssertExpectations(t)
	})
}
