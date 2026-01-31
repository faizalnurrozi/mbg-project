package testutil

import (
	"time"

	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/source"
	"github.com/faizalnurrozi/mbg-project/internal/domain/user"
)

// SeedAccounts seeds the basic Chart of Accounts
func SeedAccounts(db *gorm.DB) error {
	accounts := []accounting.Account{
		{ID: "acc-cash", Code: "101.01", Name: "Cash", Type: accounting.TypeAsset, IsActive: true},
		{ID: "acc-inv", Code: "102.01", Name: "Inventory", Type: accounting.TypeAsset, IsActive: true},
		{ID: "acc-ap", Code: "201.01", Name: "Accounts Payable", Type: accounting.TypeLiability, IsActive: true},
		{ID: "acc-equity", Code: "301.01", Name: "Owner Equity", Type: accounting.TypeEquity, IsActive: true},
	}

	for _, acc := range accounts {
		if err := db.FirstOrCreate(&acc, accounting.Account{ID: acc.ID}).Error; err != nil {
			return err
		}
	}
	return nil
}

// SeedUser seeds a default admin user
func SeedUser(db *gorm.DB) (*user.User, error) {
	u := &user.User{
		ID:           "user-admin",
		Username:     "admin",
		Email:        "admin@mbg.com",
		PasswordHash: "hashedpassword", // Not important for most logic tests
		Role:         "ADMIN",
		IsActive:     true,
		CreatedAt:    time.Now(),
	}

	if err := db.FirstOrCreate(u, user.User{ID: u.ID}).Error; err != nil {
		return nil, err
	}
	return u, nil
}

// SeedInventory seeds basic categories and items
func SeedInventory(db *gorm.DB, branchID string) ([]*inventory.Item, error) {
	cat := &inventory.Category{
		ID:   "cat-food",
		Name: "Food & Beverage",
	}
	if err := db.FirstOrCreate(cat, inventory.Category{ID: cat.ID}).Error; err != nil {
		return nil, err
	}

	items := []*inventory.Item{
		{ID: "item-rice", SKU: "RIC-001", Name: "Rice 5kg", CategoryID: &cat.ID, UOM: "KG"},
		{ID: "item-oil", SKU: "OIL-001", Name: "Cooking Oil 1L", CategoryID: &cat.ID, UOM: "L"},
	}

	for _, itm := range items {
		if err := db.FirstOrCreate(itm, inventory.Item{ID: itm.ID}).Error; err != nil {
			return nil, err
		}
		
		// Initialize stock if branchID is provided
		if branchID != "" {
			stock := &inventory.Stock{
				ID:        itm.ID + "-" + branchID,
				ItemID:    itm.ID,
				BranchID:  branchID,
				Quantity:  0,
				UpdatedAt: time.Now(),
			}
			db.FirstOrCreate(stock, inventory.Stock{ID: stock.ID})
		}
	}

	return items, nil
}

// SeedSupplier seeds a default supplier
func SeedSupplier(db *gorm.DB) (*source.Supplier, error) {
	s := &source.Supplier{
		ID:            "supp-global",
		Name:          "Global Foods Inc",
		ContactPerson: "John Doe",
		Email:         "info@globalfoods.com",
		IsActive:      true,
		CreatedAt:     time.Now(),
	}

	if err := db.FirstOrCreate(s, source.Supplier{ID: s.ID}).Error; err != nil {
		return nil, err
	}
	return s, nil
}
