package accounting

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

type repositoryImpl struct {
	repository.BaseRepository
}

func NewRepository(db *gorm.DB) Repository {
	return &repositoryImpl{
		BaseRepository: repository.NewBaseRepository(db),
	}
}

// Account implementation
func (r *repositoryImpl) CreateAccount(ctx context.Context, account *Account) error {
	return r.WithContext(ctx).Create(account).Error
}

func (r *repositoryImpl) UpdateAccount(ctx context.Context, account *Account) error {
	return r.WithContext(ctx).Save(account).Error
}

func (r *repositoryImpl) FindAccountByID(ctx context.Context, id string) (*Account, error) {
	var account Account
	if err := r.WithContext(ctx).First(&account, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &account, nil
}

func (r *repositoryImpl) FindAccountByCode(ctx context.Context, code string) (*Account, error) {
	var account Account
	if err := r.WithContext(ctx).Where("code = ?", code).First(&account).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &account, nil
}

func (r *repositoryImpl) ListAccounts(ctx context.Context, filter AccountFilter) ([]*Account, error) {
	var accounts []*Account
	query := r.WithContext(ctx).Model(&Account{})
	
	if filter.Type != nil {
		query = query.Where("type = ?", *filter.Type)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && *filter.Search != "" {
		s := "%" + *filter.Search + "%"
		query = query.Where("code LIKE ? OR name LIKE ?", s, s)
	}

	err := query.Order("code ASC").Find(&accounts).Error
	return accounts, err
}

// Journal Entry implementation
func (r *repositoryImpl) CreateJournalEntry(ctx context.Context, entry *JournalEntry) error {
	return r.WithContext(ctx).Create(entry).Error
}

func (r *repositoryImpl) UpdateJournalStatus(ctx context.Context, id string, status JournalStatus) error {
	return r.WithContext(ctx).Model(&JournalEntry{}).Where("id = ?", id).Update("status", status).Error
}

func (r *repositoryImpl) FindJournalEntryByID(ctx context.Context, id string) (*JournalEntry, error) {
	var entry JournalEntry
	if err := r.WithContext(ctx).Preload("Items.Account").First(&entry, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &entry, nil
}

func (r *repositoryImpl) ListJournalEntries(ctx context.Context, filter JournalFilter, params repository.PaginationParams) ([]*JournalEntry, int64, error) {
	var entries []*JournalEntry
	var total int64

	query := r.WithContext(ctx).Model(&JournalEntry{})
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.StartDate != nil {
		query = query.Where("entry_date >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("entry_date <= ?", *filter.EndDate)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&entries).Error
	return entries, total, err
}

func (r *repositoryImpl) GetAccountBalance(ctx context.Context, accountID string, endDate time.Time) (float64, error) {
	var result struct {
		Balance float64
	}
	
	err := r.WithContext(ctx).Table("journal_items").
		Select("SUM(debit - credit) as balance").
		Joins("JOIN journal_entries ON journal_entries.id = journal_items.journal_entry_id").
		Where("journal_items.account_id = ? AND journal_entries.status = 'POSTED' AND journal_entries.entry_date <= ?", accountID, endDate).
		Scan(&result).Error

	return result.Balance, err
}

func (r *repositoryImpl) ListBalances(ctx context.Context, endDate time.Time) ([]BalanceSnapshot, error) {
	var snapshots []BalanceSnapshot
	
	err := r.WithContext(ctx).Table("accounts").
		Select("accounts.id as account_id, accounts.code as account_code, accounts.name as account_name, accounts.type as account_type, COALESCE(SUM(journal_items.debit - journal_items.credit), 0) as balance").
		Joins("LEFT JOIN journal_items ON journal_items.account_id = accounts.id").
		Joins("LEFT JOIN journal_entries ON journal_entries.id = journal_items.journal_entry_id AND journal_entries.status = 'POSTED' AND journal_entries.entry_date <= ?", endDate).
		Group("accounts.id").
		Order("accounts.code").
		Scan(&snapshots).Error

	return snapshots, err
}
