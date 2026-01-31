package accounting

import (
	"time"

	"github.com/faizalnurrozi/mbg-project/internal/domain/user"
)

type AccountType string

const (
	TypeAsset     AccountType = "ASSET"
	TypeLiability AccountType = "LIABILITY"
	TypeEquity    AccountType = "EQUITY"
	TypeRevenue   AccountType = "REVENUE"
	TypeExpense   AccountType = "EXPENSE"
)

// Account represents a Chart of Account entry
type Account struct {
	ID          string      `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Code        string      `json:"code" gorm:"uniqueIndex;type:varchar(20);not null"`
	Name        string      `json:"name" gorm:"type:varchar(100);not null"`
	Type        AccountType `json:"type" gorm:"type:varchar(20);not null"`
	ParentID    *string     `json:"parent_id,omitempty" gorm:"type:varchar(36);index"`
	Description string      `json:"description" gorm:"type:text"`
	IsActive    bool        `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time   `json:"updated_at" gorm:"autoUpdateTime"`

	// Relations
	Parent   *Account  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Account `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

type JournalStatus string

const (
	StatusDraft     JournalStatus = "DRAFT"
	StatusPosted    JournalStatus = "POSTED"
	StatusCancelled JournalStatus = "CANCELLED"
)

// JournalEntry represents a single financial transaction document
type JournalEntry struct {
	ID              string        `json:"id" gorm:"primaryKey;type:varchar(36)"`
	EntryDate       time.Time     `json:"entry_date" gorm:"type:date;not null"`
	ReferenceNumber string        `json:"reference_number" gorm:"uniqueIndex;type:varchar(50)"`
	Description     string        `json:"description" gorm:"type:text"`
	SourceDomain    string        `json:"source_domain" gorm:"type:varchar(50)"`
	SourceID        string        `json:"source_id" gorm:"type:varchar(36)"`
	Status          JournalStatus `json:"status" gorm:"type:varchar(20);default:'DRAFT'"`
	CreatedBy       string        `json:"created_by" gorm:"type:varchar(36)"`
	CreatedAt       time.Time     `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time     `json:"updated_at" gorm:"autoUpdateTime"`

	// Associations
	User  *user.User    `json:"user,omitempty" gorm:"foreignKey:CreatedBy"`
	Items []JournalItem `json:"items,omitempty" gorm:"foreignKey:JournalEntryID"`
}

// JournalItem represents one line (debit or credit) in a JournalEntry
type JournalItem struct {
	ID             string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	JournalEntryID string    `json:"journal_entry_id" gorm:"type:varchar(36);not null;index"`
	AccountID      string    `json:"account_id" gorm:"type:varchar(36);not null;index"`
	Description    string    `json:"description" gorm:"type:text"`
	Debit          float64   `json:"debit" gorm:"type:decimal(15,2);default:0"`
	Credit         float64   `json:"credit" gorm:"type:decimal(15,2);default:0"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`

	// Associations
	Account *Account `json:"account,omitempty" gorm:"foreignKey:AccountID"`
}

// BalanceSnapshot for reports
type BalanceSnapshot struct {
	AccountID   string      `json:"account_id"`
	AccountCode string      `json:"account_code"`
	AccountName string      `json:"account_name"`
	AccountType AccountType `json:"account_type"`
	Balance     float64     `json:"balance"`
}

// DTOs

type CreateAccountInput struct {
	Code        string      `json:"code" validate:"required,min=3,max=20"`
	Name        string      `json:"name" validate:"required,min=2,max=100"`
	Type        AccountType `json:"type" validate:"required,oneof=ASSET LIABILITY EQUITY REVENUE EXPENSE"`
	ParentID    *string     `json:"parent_id,omitempty"`
	Description string      `json:"description"`
}

type CreateJournalEntryInput struct {
	EntryDate       time.Time          `json:"entry_date" validate:"required"`
	ReferenceNumber string             `json:"reference_number"`
	Description     string             `json:"description"`
	SourceDomain    string             `json:"source_domain"`
	SourceID        string             `json:"source_id"`
	Items           []JournalItemInput `json:"items" validate:"required,min=2,dive"`
}

type JournalItemInput struct {
	AccountID   string  `json:"account_id" validate:"required"`
	Description string  `json:"description"`
	Debit       float64 `json:"debit" validate:"min=0"`
	Credit      float64 `json:"credit" validate:"min=0"`
}

type AccountFilter struct {
	Type     *AccountType
	IsActive *bool
	Search   *string
}

type JournalFilter struct {
	Status    *JournalStatus
	StartDate *time.Time
	EndDate   *time.Time
}
