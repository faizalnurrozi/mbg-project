package inventory

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// MockRepository is a mock of the Repository interface
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateItem(ctx context.Context, item *Item) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockRepository) UpdateItem(ctx context.Context, item *Item) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockRepository) FindItemByID(ctx context.Context, id string) (*Item, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Item), args.Error(1)
}

func (m *MockRepository) FindItemBySKU(ctx context.Context, sku string) (*Item, error) {
	args := m.Called(ctx, sku)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Item), args.Error(1)
}

func (m *MockRepository) ListItems(ctx context.Context, filter ItemFilter, params repository.PaginationParams) ([]*Item, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*Item), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) CreateCategory(ctx context.Context, category *Category) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockRepository) FindCategoryByID(ctx context.Context, id string) (*Category, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Category), args.Error(1)
}

func (m *MockRepository) ListCategories(ctx context.Context) ([]*Category, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*Category), args.Error(1)
}

func (m *MockRepository) GetStock(ctx context.Context, itemID, branchID string) (*Stock, error) {
	args := m.Called(ctx, itemID, branchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Stock), args.Error(1)
}

func (m *MockRepository) UpdateStock(ctx context.Context, stock *Stock) error {
	args := m.Called(ctx, stock)
	return args.Error(0)
}

func (m *MockRepository) CreateStock(ctx context.Context, stock *Stock) error {
	args := m.Called(ctx, stock)
	return args.Error(0)
}

func (m *MockRepository) ListStock(ctx context.Context, branchID string, params repository.PaginationParams) ([]*Stock, int64, error) {
	args := m.Called(ctx, branchID, params)
	return args.Get(0).([]*Stock), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) CreateMovement(ctx context.Context, movement *StockMovement) error {
	args := m.Called(ctx, movement)
	return args.Error(0)
}

func (m *MockRepository) ListMovements(ctx context.Context, itemID, branchID string, params repository.PaginationParams) ([]*StockMovement, int64, error) {
	args := m.Called(ctx, itemID, branchID, params)
	return args.Get(0).([]*StockMovement), args.Get(1).(int64), args.Error(2)
}

// BaseRepository methods
func (m *MockRepository) GetDB() *gorm.DB { return nil }
func (m *MockRepository) WithContext(ctx context.Context) *gorm.DB { return nil }
func (m *MockRepository) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestCreateItem(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockRepository)
		s := NewService(mockRepo, nil, nil)
		input := CreateItemInput{
			SKU:  "ITM-001",
			Name: "Test Item",
			UOM:  "PCS",
		}
		mockRepo.On("FindItemBySKU", ctx, input.SKU).Return(nil, common.ErrNotFound)
		mockRepo.On("CreateItem", ctx, mock.AnythingOfType("*inventory.Item")).Return(nil)

		item, err := s.CreateItem(ctx, input)
		assert.NoError(t, err)
		assert.NotNil(t, item)
		assert.Equal(t, input.SKU, item.SKU)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Duplicate SKU", func(t *testing.T) {
		mockRepo := new(MockRepository)
		s := NewService(mockRepo, nil, nil)
		input := CreateItemInput{SKU: "ITM-001", Name: "Test Item", UOM: "PCS"}
		mockRepo.On("FindItemBySKU", ctx, input.SKU).Return(&Item{SKU: "ITM-001"}, nil)

		item, err := s.CreateItem(ctx, input)
		assert.Error(t, err)
		assert.Nil(t, item)
		assert.Contains(t, err.Error(), "already exists")
		mockRepo.AssertExpectations(t)
	})
}

func TestRecordMovement(t *testing.T) {
	ctx := context.Background()
	itemID := "item-1"
	branchID := "branch-1"
	userID := "user-1"

	t.Run("Stock In Success", func(t *testing.T) {
		mockRepo := new(MockRepository)
		s := NewService(mockRepo, nil, nil)
		input := RecordMovementInput{
			ItemID:       itemID,
			DestBranchID: &branchID,
			Type:         MovementTypeIn,
			Quantity:     10,
		}
		item := &Item{ID: itemID}
		mockRepo.On("FindItemByID", ctx, itemID).Return(item, nil)
		mockRepo.On("GetStock", ctx, itemID, branchID).Return(nil, common.ErrNotFound)
		mockRepo.On("CreateStock", ctx, mock.AnythingOfType("*inventory.Stock")).Return(nil)
		mockRepo.On("UpdateStock", ctx, mock.AnythingOfType("*inventory.Stock")).Return(nil)
		mockRepo.On("CreateMovement", ctx, mock.AnythingOfType("*inventory.StockMovement")).Return(nil)

		err := s.RecordMovement(ctx, input, userID)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Stock Out Success", func(t *testing.T) {
		mockRepo := new(MockRepository)
		s := NewService(mockRepo, nil, nil)
		input := RecordMovementInput{
			ItemID:         itemID,
			SourceBranchID: &branchID,
			Type:           MovementTypeOut,
			Quantity:       5,
		}
		item := &Item{ID: itemID}
		stock := &Stock{ItemID: itemID, BranchID: branchID, Quantity: 10}
		mockRepo.On("FindItemByID", ctx, itemID).Return(item, nil)
		mockRepo.On("GetStock", ctx, itemID, branchID).Return(stock, nil)
		mockRepo.On("UpdateStock", ctx, mock.AnythingOfType("*inventory.Stock")).Return(nil)
		mockRepo.On("CreateMovement", ctx, mock.AnythingOfType("*inventory.StockMovement")).Return(nil)

		err := s.RecordMovement(ctx, input, userID)
		assert.NoError(t, err)
		assert.Equal(t, float64(5), stock.Quantity)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Stock Out Insufficient", func(t *testing.T) {
		mockRepo := new(MockRepository)
		s := NewService(mockRepo, nil, nil)
		input := RecordMovementInput{
			ItemID:         itemID,
			SourceBranchID: &branchID,
			Type:           MovementTypeOut,
			Quantity:       15,
		}
		item := &Item{ID: itemID}
		stock := &Stock{ItemID: itemID, BranchID: branchID, Quantity: 10}
		mockRepo.On("FindItemByID", ctx, itemID).Return(item, nil)
		mockRepo.On("GetStock", ctx, itemID, branchID).Return(stock, nil)

		err := s.RecordMovement(ctx, input, userID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient stock")
		mockRepo.AssertExpectations(t)
	})

	t.Run("Stock Transfer Success", func(t *testing.T) {
		mockRepo := new(MockRepository)
		s := NewService(mockRepo, nil, nil)
		srcBranch := "src"
		destBranch := "dest"
		input := RecordMovementInput{
			ItemID:         itemID,
			SourceBranchID: &srcBranch,
			DestBranchID:   &destBranch,
			Type:           MovementTypeTransfer,
			Quantity:       5,
		}
		item := &Item{ID: itemID}
		srcStock := &Stock{ItemID: itemID, BranchID: srcBranch, Quantity: 10}
		destStock := &Stock{ItemID: itemID, BranchID: destBranch, Quantity: 2}

		mockRepo.On("FindItemByID", ctx, itemID).Return(item, nil)
		mockRepo.On("GetStock", ctx, itemID, srcBranch).Return(srcStock, nil)
		mockRepo.On("GetStock", ctx, itemID, destBranch).Return(destStock, nil)
		mockRepo.On("UpdateStock", ctx, srcStock).Return(nil)
		mockRepo.On("UpdateStock", ctx, destStock).Return(nil)
		mockRepo.On("CreateMovement", ctx, mock.AnythingOfType("*inventory.StockMovement")).Return(nil)

		err := s.RecordMovement(ctx, input, userID)
		assert.NoError(t, err)
		assert.Equal(t, float64(5), srcStock.Quantity)
		assert.Equal(t, float64(7), destStock.Quantity)
		mockRepo.AssertExpectations(t)
	})
}
