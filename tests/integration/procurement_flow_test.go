package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/source"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// MockRepository satisfies inventory.Repository, source.Repository, and accounting.Repository
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

// Procurement methods
func (m *MockRepository) CreateProcurementOrder(ctx context.Context, order *source.ProcurementOrder) error {
	return m.Called(ctx, order).Error(0)
}
func (m *MockRepository) UpdateProcurementOrder(ctx context.Context, order *source.ProcurementOrder) error {
	return m.Called(ctx, order).Error(0)
}
func (m *MockRepository) FindProcurementOrderByID(ctx context.Context, id string) (*source.ProcurementOrder, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*source.ProcurementOrder), args.Error(1)
}
func (m *MockRepository) CreateSupplier(ctx context.Context, supplier *source.Supplier) error { return nil }
func (m *MockRepository) UpdateSupplier(ctx context.Context, supplier *source.Supplier) error { return nil }
func (m *MockRepository) DeleteSupplier(ctx context.Context, id string) error { return nil }
func (m *MockRepository) FindSupplierByID(ctx context.Context, id string) (*source.Supplier, error) { return nil, nil }
func (m *MockRepository) ListSuppliers(ctx context.Context, filter source.SupplierFilter, params repository.PaginationParams) ([]*source.Supplier, int64, error) { return nil, 0, nil }
func (m *MockRepository) FindProcurementOrderByNumber(ctx context.Context, number string) (*source.ProcurementOrder, error) { return nil, nil }
func (m *MockRepository) ListProcurementOrders(ctx context.Context, filter source.ProcurementFilter, params repository.PaginationParams) ([]*source.ProcurementOrder, int64, error) { return nil, 0, nil }

// Inventory methods
func (m *MockRepository) FindItemByID(ctx context.Context, id string) (*inventory.Item, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*inventory.Item), args.Error(1)
}
func (m *MockRepository) GetStock(ctx context.Context, itemID, branchID string) (*inventory.Stock, error) {
	args := m.Called(ctx, itemID, branchID)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*inventory.Stock), args.Error(1)
}
func (m *MockRepository) UpdateStock(ctx context.Context, stock *inventory.Stock) error {
	return m.Called(ctx, stock).Error(0)
}
func (m *MockRepository) CreateMovement(ctx context.Context, movement *inventory.StockMovement) error {
	return m.Called(ctx, movement).Error(0)
}
func (m *MockRepository) CreateItem(ctx context.Context, item *inventory.Item) error { return nil }
func (m *MockRepository) UpdateItem(ctx context.Context, item *inventory.Item) error { return nil }
func (m *MockRepository) FindItemBySKU(ctx context.Context, sku string) (*inventory.Item, error) { return nil, nil }
func (m *MockRepository) ListItems(ctx context.Context, filter inventory.ItemFilter, params repository.PaginationParams) ([]*inventory.Item, int64, error) { return nil, 0, nil }
func (m *MockRepository) CreateCategory(ctx context.Context, category *inventory.Category) error { return nil }
func (m *MockRepository) FindCategoryByID(ctx context.Context, id string) (*inventory.Category, error) { return nil, nil }
func (m *MockRepository) ListCategories(ctx context.Context) ([]*inventory.Category, error) { return nil, nil }
func (m *MockRepository) CreateStock(ctx context.Context, stock *inventory.Stock) error { return nil }
func (m *MockRepository) ListStock(ctx context.Context, branchID string, params repository.PaginationParams) ([]*inventory.Stock, int64, error) { return nil, 0, nil }
func (m *MockRepository) ListMovements(ctx context.Context, itemID, branchID string, params repository.PaginationParams) ([]*inventory.StockMovement, int64, error) { return nil, 0, nil }

// Accounting methods
func (m *MockRepository) CreateJournalEntry(ctx context.Context, entry *accounting.JournalEntry) error {
	return m.Called(ctx, entry).Error(0)
}
func (m *MockRepository) CreateAccount(ctx context.Context, account *accounting.Account) error { return nil }
func (m *MockRepository) UpdateAccount(ctx context.Context, account *accounting.Account) error { return nil }
func (m *MockRepository) FindAccountByID(ctx context.Context, id string) (*accounting.Account, error) { return nil, nil }
func (m *MockRepository) FindAccountByCode(ctx context.Context, code string) (*accounting.Account, error) { return nil, nil }
func (m *MockRepository) ListAccounts(ctx context.Context, filter accounting.AccountFilter) ([]*accounting.Account, error) { return nil, nil }
func (m *MockRepository) FindJournalEntryByID(ctx context.Context, id string) (*accounting.JournalEntry, error) { return nil, nil }
func (m *MockRepository) UpdateJournalStatus(ctx context.Context, id string, status accounting.JournalStatus) error { return nil }
func (m *MockRepository) ListJournalEntries(ctx context.Context, filter accounting.JournalFilter, params repository.PaginationParams) ([]*accounting.JournalEntry, int64, error) { return nil, 0, nil }
func (m *MockRepository) ListBalances(ctx context.Context, endDate time.Time) ([]accounting.BalanceSnapshot, error) { return nil, nil }
func (m *MockRepository) GetAccountBalance(ctx context.Context, accountID string, endDate time.Time) (float64, error) { return 0, nil }

// BaseRepository methods
func (m *MockRepository) GetDB() *gorm.DB { return nil }
func (m *MockRepository) WithContext(ctx context.Context) *gorm.DB { return nil }

type ProcurementFlowTestSuite struct {
	suite.Suite
	repo          *MockRepository
	inventorySvc  inventory.Service
	accountingSvc accounting.Service
	sourceSvc     source.Service
}

func (s *ProcurementFlowTestSuite) SetupTest() {
	s.repo = new(MockRepository)
	s.inventorySvc = inventory.NewService(s.repo, nil, nil)
	s.accountingSvc = accounting.NewService(s.repo, nil, nil)
	s.sourceSvc = source.NewService(s.repo, s.inventorySvc, s.accountingSvc, nil, nil)
}

func TestProcurementFlow(t *testing.T) {
	suite.Run(t, new(ProcurementFlowTestSuite))
}

func (s *ProcurementFlowTestSuite) TestFullProcurementToLedgerFlow() {
	ctx := context.Background()
	userID := "user-123"
	orderID := "po-456"
	branchID := "branch-789"
	itemID := "item-001"

	order := &source.ProcurementOrder{
		ID:          orderID,
		OrderNumber: "PO-20231027-001",
		BranchID:    branchID,
		Status:      source.StatusPending,
		TotalAmount: 1000000,
		Items: []source.ProcurementOrderItem{
			{ItemID: itemID, Quantity: 20},
		},
	}
	s.repo.On("FindProcurementOrderByID", mock.Anything, orderID).Return(order, nil)
	s.repo.On("UpdateProcurementOrder", mock.Anything, mock.MatchedBy(func(o *source.ProcurementOrder) bool {
		return o.Status == source.StatusReceived
	})).Return(nil)
	s.repo.On("FindItemByID", mock.Anything, itemID).Return(&inventory.Item{ID: itemID}, nil)
	s.repo.On("GetStock", mock.Anything, itemID, branchID).Return(&inventory.Stock{ItemID: itemID, BranchID: branchID, Quantity: 5}, nil)
	s.repo.On("UpdateStock", mock.Anything, mock.MatchedBy(func(st *inventory.Stock) bool {
		return st.Quantity == 25
	})).Return(nil)
	s.repo.On("CreateMovement", mock.Anything, mock.Anything).Return(nil)
	s.repo.On("CreateJournalEntry", mock.Anything, mock.MatchedBy(func(je *accounting.JournalEntry) bool {
		return je.SourceDomain == "SOURCE" && je.ReferenceNumber == order.OrderNumber
	})).Return(nil)

	err := s.sourceSvc.ReceiveProcurementOrder(ctx, orderID, userID)

	assert.NoError(s.T(), err)
	s.repo.AssertExpectations(s.T())
}
