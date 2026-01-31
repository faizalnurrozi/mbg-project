package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/employee"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
	"github.com/faizalnurrozi/mbg-project/pkg/testutil"
)

type EmployeeIntegrationSuite struct {
	suite.Suite
	db      *gorm.DB
	service employee.Service
}

func (s *EmployeeIntegrationSuite) SetupSuite() {
	db, _, err := testutil.SetupTestDBWithName("employee-db")
	s.Require().NoError(err)
	s.db = db

	err = testutil.MigrateSchemas(db, &employee.Employee{})
	s.Require().NoError(err)

	log := logger.NewDefaultLogger()
	repo := employee.NewRepository(db)
	s.service = employee.NewService(repo, nil, log)
}

func (s *EmployeeIntegrationSuite) TestEmployeeCRUD() {
	ctx := context.Background()

	// 1. Create Employee
	input := employee.CreateEmployeeInput{
		Name:     "John Doe",
		Position: "Manager",
		BranchID: "BRANCH-001",
		Phone:    "08123456789",
		Email:    "john@example.com",
		Address:  "Jl. Merdeka No. 1",
	}
	emp, err := s.service.CreateEmployee(ctx, input)
	s.Require().NoError(err)
	s.NotEmpty(emp.ID)
	s.Equal(input.Name, emp.Name)

	// 2. Get Employee
	retrieved, err := s.service.GetEmployee(ctx, emp.ID)
	s.Require().NoError(err)
	s.Equal(emp.ID, retrieved.ID)
	s.Equal(emp.Name, retrieved.Name)

	// 3. Update Employee
	newName := "John Smith"
	updateInput := employee.UpdateEmployeeInput{
		Name: &newName,
	}
	updated, err := s.service.UpdateEmployee(ctx, emp.ID, updateInput)
	s.Require().NoError(err)
	s.Equal(newName, updated.Name)

	// 4. List Employees
	filter := employee.EmployeeFilter{}
	employees, total, err := s.service.ListEmployees(ctx, filter, 1, 10)
	s.Require().NoError(err)
	s.True(total >= 1)
	s.NotEmpty(employees)

	// 5. Delete Employee
	err = s.service.DeleteEmployee(ctx, emp.ID)
	s.Require().NoError(err)

	_, err = s.service.GetEmployee(ctx, emp.ID)
	s.Error(err)
}

func TestEmployeeIntegration(t *testing.T) {
	suite.Run(t, new(EmployeeIntegrationSuite))
}
