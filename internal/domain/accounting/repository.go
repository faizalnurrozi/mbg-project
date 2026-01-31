package accounting

import (
	"context"
	"time"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for chart of accounts and journal entries
type Repository interface {
	repository.BaseRepository

	// Account operations
	CreateAccount(ctx context.Context, account *Account) error
	UpdateAccount(ctx context.Context, account *Account) error
	FindAccountByID(ctx context.Context, id string) (*Account, error)
	FindAccountByCode(ctx context.Context, code string) (*Account, error)
	ListAccounts(ctx context.Context, filter AccountFilter) ([]*Account, error)

	// Journal Entry operations
	CreateJournalEntry(ctx context.Context, entry *JournalEntry) error
	UpdateJournalStatus(ctx context.Context, id string, status JournalStatus) error
	FindJournalEntryByID(ctx context.Context, id string) (*JournalEntry, error)
	ListJournalEntries(ctx context.Context, filter JournalFilter, params repository.PaginationParams) ([]*JournalEntry, int64, error)

	// Reporting / Calculation
	GetAccountBalance(ctx context.Context, accountID string, endDate time.Time) (float64, error)
	ListBalances(ctx context.Context, endDate time.Time) ([]BalanceSnapshot, error)
}
