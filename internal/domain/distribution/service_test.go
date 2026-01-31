package distribution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// MockRepository is a mock of the distribution.Repository interface
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateSchool(ctx context.Context, school *School) error {
	args := m.Called(ctx, school)
	return args.Error(0)
}

func (m *MockRepository) UpdateSchool(ctx context.Context, school *School) error {
	args := m.Called(ctx, school)
	return args.Error(0)
}

func (m *MockRepository) FindSchoolByID(ctx context.Context, id string) (*School, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*School), args.Error(1)
}

func (m *MockRepository) FindSchoolByNPSN(ctx context.Context, npsn string) (*School, error) {
	args := m.Called(ctx, npsn)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*School), args.Error(1)
}

func (m *MockRepository) ListSchools(ctx context.Context, filter SchoolFilter, params repository.PaginationParams) ([]*School, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*School), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) CreateDistributionOrder(ctx context.Context, order *DistributionOrder) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockRepository) UpdateDistributionOrder(ctx context.Context, order *DistributionOrder) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockRepository) FindDistributionOrderByID(ctx context.Context, id string) (*DistributionOrder, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DistributionOrder), args.Error(1)
}

func (m *MockRepository) FindDistributionOrderByNumber(ctx context.Context, number string) (*DistributionOrder, error) {
	args := m.Called(ctx, number)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DistributionOrder), args.Error(1)
}

func (m *MockRepository) ListDistributionOrders(ctx context.Context, filter DistributionFilter, params repository.PaginationParams) ([]*DistributionOrder, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*DistributionOrder), args.Get(1).(int64), args.Error(2)
}

// BaseRepository methods
func (m *MockRepository) GetDB() *gorm.DB { return nil }
func (m *MockRepository) WithContext(ctx context.Context) *gorm.DB { return nil }
func (m *MockRepository) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

// MockInventoryService is a mock of the inventory.Service interface
type MockInventoryService struct {
	mock.Mock
}

func (m *MockInventoryService) CreateCategory(ctx context.Context, input inventory.CreateCategoryInput) (*inventory.Category, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*inventory.Category), args.Error(1)
}

func (m *MockInventoryService) ListCategories(ctx context.Context) ([]*inventory.Category, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*inventory.Category), args.Error(1)
}

func (m *MockInventoryService) CreateItem(ctx context.Context, input inventory.CreateItemInput) (*inventory.Item, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*inventory.Item), args.Error(1)
}

func (m *MockInventoryService) ListItems(ctx context.Context, filter inventory.ItemFilter, page, pageSize int) ([]*inventory.Item, int64, error) {
	args := m.Called(ctx, filter, page, pageSize)
	return args.Get(0).([]*inventory.Item), args.Get(1).(int64), args.Error(2)
}

func (m *MockInventoryService) GetItem(ctx context.Context, id string) (*inventory.Item, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*inventory.Item), args.Error(1)
}

func (m *MockInventoryService) RecordMovement(ctx context.Context, input inventory.RecordMovementInput, userID string) error {
	args := m.Called(ctx, input, userID)
	return args.Error(0)
}

func (m *MockInventoryService) GetStockLevel(ctx context.Context, itemID, branchID string) (float64, error) {
	args := m.Called(ctx, itemID, branchID)
	return args.Get(0).(float64), args.Error(1)
}

func (m *MockInventoryService) ListBranchStock(ctx context.Context, branchID string, page, pageSize int) ([]*inventory.Stock, int64, error) {
	args := m.Called(ctx, branchID, page, pageSize)
	return args.Get(0).([]*inventory.Stock), args.Get(1).(int64), args.Error(2)
}

func TestShipDistributionOrder(t *testing.T) {
	ctx := context.Background()
	orderID := "order-1"
	userID := "user-1"
	branchID := "branch-1"

	t.Run("Success and trigger stock deduction", func(t *testing.T) {
		mockRepo := new(MockRepository)
		mockInvSvc := new(MockInventoryService)
		s := NewService(mockRepo, mockInvSvc, nil, nil)

		order := &DistributionOrder{
			ID:          orderID,
			BranchID:    branchID,
			OrderNumber: "DO-001",
			Status:      StatusPending,
			Items: []DistributionOrderItem{
				{ItemID: "item-1", Quantity: 5},
			},
		}

		mockRepo.On("FindDistributionOrderByID", ctx, orderID).Return(order, nil)
		mockRepo.On("UpdateDistributionOrder", ctx, mock.AnythingOfType("*distribution.DistributionOrder")).Return(nil)
		mockInvSvc.On("RecordMovement", ctx, mock.MatchedBy(func(input inventory.RecordMovementInput) bool {
			return input.ItemID == "item-1" && input.Quantity == 5 && *input.SourceBranchID == branchID && input.Type == inventory.MovementTypeOut
		}), userID).Return(nil)

		err := s.ShipDistributionOrder(ctx, orderID, userID)

		assert.NoError(t, err)
		assert.Equal(t, StatusShipped, order.Status)
		mockRepo.AssertExpectations(t)
		mockInvSvc.AssertExpectations(t)
	})

	t.Run("Invalid status should error", func(t *testing.T) {
		mockRepo := new(MockRepository)
		mockInvSvc := new(MockInventoryService)
		s := NewService(mockRepo, mockInvSvc, nil, nil)

		order := &DistributionOrder{ID: orderID, Status: StatusShipped}
		mockRepo.On("FindDistributionOrderByID", ctx, orderID).Return(order, nil)

		err := s.ShipDistributionOrder(ctx, orderID, userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only pending orders can be shipped")
	})
}
