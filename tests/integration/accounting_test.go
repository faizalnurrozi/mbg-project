package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
	"github.com/faizalnurrozi/mbg-project/pkg/testutil"
)

type AccountingIntegrationSuite struct {
	suite.Suite
	db      *gorm.DB
	service accounting.Service
}

func (s *AccountingIntegrationSuite) SetupSuite() {
	db, _, err := testutil.SetupTestDBWithName("accounting-db")
	s.Require().NoError(err)
	s.db = db

	err = testutil.MigrateSchemas(db, &accounting.Account{}, &accounting.JournalEntry{}, &accounting.JournalItem{})
	s.Require().NoError(err)

	log := logger.NewDefaultLogger()
	repo := accounting.NewRepository(db)
	s.service = accounting.NewService(repo, nil, log)
}

func (s *AccountingIntegrationSuite) TestAccountCRUD() {
	ctx := context.Background()

	// 1. Create Account
	input := accounting.CreateAccountInput{
		Code:        "101.01",
		Name:        "Cash at Bank",
		Type:        accounting.TypeAsset,
		Description: "Primary bank account",
	}
	acc, err := s.service.CreateAccount(ctx, input)
	s.Require().NoError(err)
	s.NotEmpty(acc.ID)
	s.Equal(input.Code, acc.Code)

	// 2. Get Account
	retrieved, err := s.service.GetAccount(ctx, acc.ID)
	s.Require().NoError(err)
	s.Equal(acc.ID, retrieved.ID)

	// 3. List Accounts
	accounts, err := s.service.ListAccounts(ctx, accounting.AccountFilter{})
	s.Require().NoError(err)
	s.NotEmpty(accounts)
}

func (s *AccountingIntegrationSuite) TestJournalFlow() {
	ctx := context.Background()
	userID := "user-admin"

	// 1. Create two accounts for double-entry
	acc1, _ := s.service.CreateAccount(ctx, accounting.CreateAccountInput{Code: "ACC-01", Name: "Account 1", Type: accounting.TypeAsset})
	acc2, _ := s.service.CreateAccount(ctx, accounting.CreateAccountInput{Code: "ACC-02", Name: "Account 2", Type: accounting.TypeEquity})

	// 2. Create Journal Entry
	input := accounting.CreateJournalEntryInput{
		EntryDate:   time.Now(),
		Description: "Initial investment",
		Items: []accounting.JournalItemInput{
			{AccountID: acc1.ID, Debit: 1000, Credit: 0, Description: "Bank deposit"},
			{AccountID: acc2.ID, Debit: 0, Credit: 1000, Description: "Capital contribution"},
		},
	}
	entry, err := s.service.CreateJournalEntry(ctx, input, userID)
	s.Require().NoError(err)
	s.Equal(accounting.StatusDraft, entry.Status)

	// 3. Post Journal Entry
	err = s.service.PostJournalEntry(ctx, entry.ID)
	s.Require().NoError(err)

	updated, err := s.service.GetJournalEntry(ctx, entry.ID)
	s.Require().NoError(err)
	s.Equal(accounting.StatusPosted, updated.Status)

	// 4. Verify balanced validation
	inputInvalid := accounting.CreateJournalEntryInput{
		EntryDate: time.Now(),
		Items: []accounting.JournalItemInput{
			{AccountID: acc1.ID, Debit: 1000, Credit: 0},
			{AccountID: acc2.ID, Debit: 0, Credit: 500}, // Unbalanced
		},
	}
	_, err = s.service.CreateJournalEntry(ctx, inputInvalid, userID)
	s.Error(err)
}

func TestAccountingIntegration(t *testing.T) {
	suite.Run(t, new(AccountingIntegrationSuite))
}
