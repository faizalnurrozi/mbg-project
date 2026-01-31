package source

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// MockRepository is a mock of the source.Repository interface
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateSupplier(ctx context.Context, supplier *Supplier) error {
	args := m.Called(ctx, supplier)
	return args.Error(0)
}

func (m *MockRepository) UpdateSupplier(ctx context.Context, supplier *Supplier) error {
	args := m.Called(ctx, supplier)
	return args.Error(0)
}

func (m *MockRepository) DeleteSupplier(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRepository) FindSupplierByID(ctx context.Context, id string) (*Supplier, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Supplier), args.Error(1)
}

func (m *MockRepository) ListSuppliers(ctx context.Context, filter SupplierFilter, params repository.PaginationParams) ([]*Supplier, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*Supplier), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) CreateProcurementOrder(ctx context.Context, order *ProcurementOrder) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockRepository) UpdateProcurementOrder(ctx context.Context, order *ProcurementOrder) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockRepository) FindProcurementOrderByID(ctx context.Context, id string) (*ProcurementOrder, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ProcurementOrder), args.Error(1)
}

func (m *MockRepository) FindProcurementOrderByNumber(ctx context.Context, number string) (*ProcurementOrder, error) {
	args := m.Called(ctx, number)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ProcurementOrder), args.Error(1)
}

func (m *MockRepository) ListProcurementOrders(ctx context.Context, filter ProcurementFilter, params repository.PaginationParams) ([]*ProcurementOrder, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*ProcurementOrder), args.Get(1).(int64), args.Error(2)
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

// MockAccountingService is a mock of the accounting.Service interface
type MockAccountingService struct {
	mock.Mock
}

func (m *MockAccountingService) CreateAccount(ctx context.Context, input accounting.CreateAccountInput) (*accounting.Account, error) {
	args := m.Called(ctx, input)
	return args.Get(0).(*accounting.Account), args.Error(1)
}

func (m *MockAccountingService) ListAccounts(ctx context.Context, filter accounting.AccountFilter) ([]*accounting.Account, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*accounting.Account), args.Error(1)
}

func (m *MockAccountingService) GetAccount(ctx context.Context, id string) (*accounting.Account, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*accounting.Account), args.Error(1)
}

func (m *MockAccountingService) CreateJournalEntry(ctx context.Context, input accounting.CreateJournalEntryInput, userID string) (*accounting.JournalEntry, error) {
	args := m.Called(ctx, input, userID)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*accounting.JournalEntry), args.Error(1)
}

func (m *MockAccountingService) PostJournalEntry(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockAccountingService) GetJournalEntry(ctx context.Context, id string) (*accounting.JournalEntry, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*accounting.JournalEntry), args.Error(1)
}

func (m *MockAccountingService) ListJournalEntries(ctx context.Context, filter accounting.JournalFilter, page, pageSize int) ([]*accounting.JournalEntry, int64, error) {
	args := m.Called(ctx, filter, page, pageSize)
	return args.Get(0).([]*accounting.JournalEntry), args.Get(1).(int64), args.Error(2)
}

func (m *MockAccountingService) GetBalanceSheet(ctx context.Context, date time.Time) ([]accounting.BalanceSnapshot, error) {
	args := m.Called(ctx, date)
	return args.Get(0).([]accounting.BalanceSnapshot), args.Error(1)
}

func TestReceiveProcurementOrder(t *testing.T) {
	ctx := context.Background()
	orderID := "order-1"
	userID := "user-1"
	branchID := "branch-1"

	t.Run("Success and trigger inventory and accounting update", func(t *testing.T) {
		mockRepo := new(MockRepository)
		mockInvSvc := new(MockInventoryService)
		mockAccSvc := new(MockAccountingService)
		s := NewService(mockRepo, mockInvSvc, mockAccSvc, nil, nil)

		order := &ProcurementOrder{
			ID:          orderID,
			BranchID:    branchID,
			OrderNumber: "PO-001",
			Status:      StatusPending,
			TotalAmount: 500000,
			Items: []ProcurementOrderItem{
				{ItemID: "item-1", Quantity: 10},
			},
		}

		mockRepo.On("FindProcurementOrderByID", ctx, orderID).Return(order, nil)
		mockRepo.On("UpdateProcurementOrder", ctx, mock.AnythingOfType("*source.ProcurementOrder")).Return(nil)
		mockInvSvc.On("RecordMovement", ctx, mock.AnythingOfType("inventory.RecordMovementInput"), userID).Return(nil)
		mockAccSvc.On("CreateJournalEntry", ctx, mock.MatchedBy(func(input accounting.CreateJournalEntryInput) bool {
			return input.ReferenceNumber == "PO-001" && len(input.Items) == 2 && input.Items[0].Debit == 500000
		}), userID).Return(&accounting.JournalEntry{}, nil)

		err := s.ReceiveProcurementOrder(ctx, orderID, userID)

		assert.NoError(t, err)
		assert.Equal(t, StatusReceived, order.Status)
		mockRepo.AssertExpectations(t)
		mockInvSvc.AssertExpectations(t)
		mockAccSvc.AssertExpectations(t)
	})

	t.Run("Invalid Status should error", func(t *testing.T) {
		mockRepo := new(MockRepository)
		mockInvSvc := new(MockInventoryService)
		mockAccSvc := new(MockAccountingService)
		s := NewService(mockRepo, mockInvSvc, mockAccSvc, nil, nil)

		order := &ProcurementOrder{ID: orderID, Status: StatusReceived}
		mockRepo.On("FindProcurementOrderByID", ctx, orderID).Return(order, nil)

		err := s.ReceiveProcurementOrder(ctx, orderID, userID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only pending or ordered")
	})
}
