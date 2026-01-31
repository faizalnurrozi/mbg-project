package accounting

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

func (m *MockRepository) CreateAccount(ctx context.Context, account *Account) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockRepository) UpdateAccount(ctx context.Context, account *Account) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockRepository) FindAccountByID(ctx context.Context, id string) (*Account, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Account), args.Error(1)
}

func (m *MockRepository) FindAccountByCode(ctx context.Context, code string) (*Account, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Account), args.Error(1)
}

func (m *MockRepository) ListAccounts(ctx context.Context, filter AccountFilter) ([]*Account, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*Account), args.Error(1)
}

func (m *MockRepository) CreateJournalEntry(ctx context.Context, entry *JournalEntry) error {
	args := m.Called(ctx, entry)
	return args.Error(0)
}

func (m *MockRepository) UpdateJournalStatus(ctx context.Context, id string, status JournalStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockRepository) FindJournalEntryByID(ctx context.Context, id string) (*JournalEntry, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*JournalEntry), args.Error(1)
}

func (m *MockRepository) ListJournalEntries(ctx context.Context, filter JournalFilter, params repository.PaginationParams) ([]*JournalEntry, int64, error) {
	args := m.Called(ctx, filter, params)
	return args.Get(0).([]*JournalEntry), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) GetAccountBalance(ctx context.Context, accountID string, endDate time.Time) (float64, error) {
	args := m.Called(ctx, accountID, endDate)
	return args.Get(0).(float64), args.Error(1)
}

func (m *MockRepository) ListBalances(ctx context.Context, endDate time.Time) ([]BalanceSnapshot, error) {
	args := m.Called(ctx, endDate)
	return args.Get(0).([]BalanceSnapshot), args.Error(1)
}

// BaseRepository methods
func (m *MockRepository) GetDB() *gorm.DB { return nil }
func (m *MockRepository) WithContext(ctx context.Context) *gorm.DB { return nil }
func (m *MockRepository) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestCreateJournalEntry(t *testing.T) {
	mockRepo := new(MockRepository)
	s := NewService(mockRepo, nil, nil) // Cache and Logger nil for simplicity in this test

	ctx := context.Background()
	userID := "user-1"
	entryDate := time.Now()

	t.Run("Valid balanced entry", func(t *testing.T) {
		input := CreateJournalEntryInput{
			EntryDate: entryDate,
			Items: []JournalItemInput{
				{AccountID: "acc-1", Debit: 100, Credit: 0},
				{AccountID: "acc-2", Debit: 0, Credit: 100},
			},
		}

		mockRepo.On("CreateJournalEntry", ctx, mock.AnythingOfType("*accounting.JournalEntry")).Return(nil)

		entry, err := s.CreateJournalEntry(ctx, input, userID)

		assert.NoError(t, err)
		assert.NotNil(t, entry)
		assert.Equal(t, StatusDraft, entry.Status)
		assert.Len(t, entry.Items, 2)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Unbalanced entry should error", func(t *testing.T) {
		input := CreateJournalEntryInput{
			EntryDate: entryDate,
			Items: []JournalItemInput{
				{AccountID: "acc-1", Debit: 100, Credit: 0},
				{AccountID: "acc-2", Debit: 0, Credit: 50},
			},
		}

		entry, err := s.CreateJournalEntry(ctx, input, userID)

		assert.Error(t, err)
		assert.Nil(t, entry)
		assert.Contains(t, err.Error(), "total debits must equal total credits")
	})
}

func TestPostJournalEntry(t *testing.T) {
	mockRepo := new(MockRepository)
	s := NewService(mockRepo, nil, nil)
	ctx := context.Background()

	t.Run("Valid draft to posted", func(t *testing.T) {
		entry := &JournalEntry{ID: "je-1", Status: StatusDraft}
		mockRepo.On("FindJournalEntryByID", ctx, "je-1").Return(entry, nil)
		mockRepo.On("UpdateJournalStatus", ctx, "je-1", StatusPosted).Return(nil)

		err := s.PostJournalEntry(ctx, "je-1")

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Already posted entry should error", func(t *testing.T) {
		entry := &JournalEntry{ID: "je-2", Status: StatusPosted}
		mockRepo.On("FindJournalEntryByID", ctx, "je-2").Return(entry, nil)

		err := s.PostJournalEntry(ctx, "je-2")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only draft entries can be posted")
	})
}
