package employee

import (
	"context"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Service defines the interface for employee management
type Service interface {
	CreateEmployee(ctx context.Context, input CreateEmployeeInput) (*Employee, error)
	GetEmployee(ctx context.Context, id string) (*Employee, error)
	GetEmployeeByUserID(ctx context.Context, userID string) (*Employee, error)
	ListEmployees(ctx context.Context, filter EmployeeFilter, page, pageSize int) ([]*Employee, int64, error)
	UpdateEmployee(ctx context.Context, id string, input UpdateEmployeeInput) (*Employee, error)
	DeleteEmployee(ctx context.Context, id string) error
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

func (s *serviceImpl) CreateEmployee(ctx context.Context, input CreateEmployeeInput) (*Employee, error) {
	emp := &Employee{
		ID:       uuid.New().String(),
		Name:     input.Name,
		Position: input.Position,
		BranchID: input.BranchID,
		UserID:   input.UserID,
		Phone:    input.Phone,
		Email:    input.Email,
		Address:  input.Address,
		IsActive: true,
	}
	if err := s.repo.Create(ctx, emp); err != nil {
		return nil, common.InternalError("failed to create employee", err)
	}
	return emp, nil
}

func (s *serviceImpl) GetEmployee(ctx context.Context, id string) (*Employee, error) {
	emp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("employee", id)
		}
		return nil, err
	}
	return emp, nil
}

func (s *serviceImpl) GetEmployeeByUserID(ctx context.Context, userID string) (*Employee, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *serviceImpl) ListEmployees(ctx context.Context, filter EmployeeFilter, page, pageSize int) ([]*Employee, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 {
		params.Page = page
	}
	if pageSize > 0 {
		params.PageSize = pageSize
	}
	return s.repo.List(ctx, filter, params)
}

func (s *serviceImpl) UpdateEmployee(ctx context.Context, id string, input UpdateEmployeeInput) (*Employee, error) {
	emp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		emp.Name = *input.Name
	}
	if input.Position != nil {
		emp.Position = *input.Position
	}
	if input.BranchID != nil {
		emp.BranchID = *input.BranchID
	}
	if input.UserID != nil {
		emp.UserID = input.UserID
	}
	if input.Phone != nil {
		emp.Phone = *input.Phone
	}
	if input.Email != nil {
		emp.Email = *input.Email
	}
	if input.Address != nil {
		emp.Address = *input.Address
	}
	if input.IsActive != nil {
		emp.IsActive = *input.IsActive
	}

	if err := s.repo.Update(ctx, emp); err != nil {
		return nil, common.InternalError("failed to update employee", err)
	}
	return emp, nil
}

func (s *serviceImpl) DeleteEmployee(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
