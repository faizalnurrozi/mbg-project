package accounting

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Service defines the interface for accounting management
type Service interface {
	// Account operations
	CreateAccount(ctx context.Context, input CreateAccountInput) (*Account, error)
	ListAccounts(ctx context.Context, filter AccountFilter) ([]*Account, error)
	GetAccount(ctx context.Context, id string) (*Account, error)

	// Journal operations
	CreateJournalEntry(ctx context.Context, input CreateJournalEntryInput, userID string) (*JournalEntry, error)
	PostJournalEntry(ctx context.Context, id string) error
	GetJournalEntry(ctx context.Context, id string) (*JournalEntry, error)
	ListJournalEntries(ctx context.Context, filter JournalFilter, page, pageSize int) ([]*JournalEntry, int64, error)

	// Reports
	GetBalanceSheet(ctx context.Context, date time.Time) ([]BalanceSnapshot, error)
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

func (s *serviceImpl) CreateAccount(ctx context.Context, input CreateAccountInput) (*Account, error) {
	// Check if code exists
	if _, err := s.repo.FindAccountByCode(ctx, input.Code); err == nil {
		return nil, common.ConflictError("account code already exists")
	}

	acc := &Account{
		ID:          uuid.New().String(),
		Code:        input.Code,
		Name:        input.Name,
		Type:        input.Type,
		ParentID:    input.ParentID,
		Description: input.Description,
		IsActive:    true,
	}

	if err := s.repo.CreateAccount(ctx, acc); err != nil {
		return nil, common.InternalError("failed to create account", err)
	}
	return acc, nil
}

func (s *serviceImpl) ListAccounts(ctx context.Context, filter AccountFilter) ([]*Account, error) {
	return s.repo.ListAccounts(ctx, filter)
}

func (s *serviceImpl) GetAccount(ctx context.Context, id string) (*Account, error) {
	return s.repo.FindAccountByID(ctx, id)
}

func (s *serviceImpl) CreateJournalEntry(ctx context.Context, input CreateJournalEntryInput, userID string) (*JournalEntry, error) {
	// Validate debits == credits
	var totalDebit, totalCredit float64
	for _, item := range input.Items {
		totalDebit += item.Debit
		totalCredit += item.Credit
	}

	if totalDebit != totalCredit {
		return nil, common.ValidationError("total debits must equal total credits", "items")
	}

	// Generate reference if empty
	ref := input.ReferenceNumber
	if ref == "" {
		ref = fmt.Sprintf("JE-%s-%s", time.Now().Format("20060102"), uuid.New().String()[:8])
	}

	entry := &JournalEntry{
		ID:              uuid.New().String(),
		EntryDate:       input.EntryDate,
		ReferenceNumber: ref,
		Description:     input.Description,
		SourceDomain:    input.SourceDomain,
		SourceID:        input.SourceID,
		Status:          StatusDraft,
		CreatedBy:       userID,
		Items:           make([]JournalItem, 0),
	}

	for _, itemInput := range input.Items {
		entry.Items = append(entry.Items, JournalItem{
			ID:             uuid.New().String(),
			JournalEntryID: entry.ID,
			AccountID:      itemInput.AccountID,
			Description:    itemInput.Description,
			Debit:          itemInput.Debit,
			Credit:         itemInput.Credit,
		})
	}

	if err := s.repo.CreateJournalEntry(ctx, entry); err != nil {
		return nil, common.InternalError("failed to create journal entry", err)
	}
	return entry, nil
}

func (s *serviceImpl) PostJournalEntry(ctx context.Context, id string) error {
	entry, err := s.repo.FindJournalEntryByID(ctx, id)
	if err != nil { return err }
	if entry.Status != StatusDraft {
		return common.ValidationError("only draft entries can be posted", "status")
	}
	return s.repo.UpdateJournalStatus(ctx, id, StatusPosted)
}

func (s *serviceImpl) GetJournalEntry(ctx context.Context, id string) (*JournalEntry, error) {
	return s.repo.FindJournalEntryByID(ctx, id)
}

func (s *serviceImpl) ListJournalEntries(ctx context.Context, filter JournalFilter, page, pageSize int) ([]*JournalEntry, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 { params.Page = page }
	if pageSize > 0 { params.PageSize = pageSize }
	return s.repo.ListJournalEntries(ctx, filter, params)
}

func (s *serviceImpl) GetBalanceSheet(ctx context.Context, date time.Time) ([]BalanceSnapshot, error) {
	return s.repo.ListBalances(ctx, date)
}
