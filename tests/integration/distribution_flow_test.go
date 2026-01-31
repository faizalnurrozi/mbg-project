package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/distribution"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/user"
	"github.com/faizalnurrozi/mbg-project/pkg/testutil"
)

type DistributionDBTestSuite struct {
	suite.Suite
	db           *gorm.DB
	cleanup      func()
	distSvc      distribution.Service
	invSvc       inventory.Service
	testUser     *user.User
	branchID     string
}

func (s *DistributionDBTestSuite) SetupSuite() {
	db, cleanup, err := testutil.SetupTestDBWithName("distribution-db")
	s.NoError(err)
	s.db = db
	s.cleanup = cleanup

	// Run migrations
	err = testutil.MigrateSchemas(s.db,
		&user.User{},
		&inventory.Category{},
		&inventory.Item{},
		&inventory.Stock{},
		&inventory.StockMovement{},
		&distribution.School{},
		&distribution.DistributionOrder{},
		&distribution.DistributionOrderItem{},
	)
	s.NoError(err)

	// Initialize real services with real repositories
	invRepo := inventory.NewRepository(s.db)
	s.invSvc = inventory.NewService(invRepo, nil, nil)

	distRepo := distribution.NewRepository(s.db)
	s.distSvc = distribution.NewService(distRepo, s.invSvc, nil, nil)

	// Seed data
	s.branchID = "branch-jakarta"
	s.testUser, err = testutil.SeedUser(s.db)
	s.NoError(err)
	
	_, err = testutil.SeedInventory(s.db, s.branchID)
	s.NoError(err)
}

func (s *DistributionDBTestSuite) TearDownSuite() {
	s.cleanup()
}

func (s *DistributionDBTestSuite) SetupTest() {
	// Clean specific tables before each test
	testutil.ClearTables(s.db, "distribution_orders", "distribution_order_items")
}

func (s *DistributionDBTestSuite) TestDistributionShipmentFlow() {
	ctx := context.Background()
	
	// 1. Prepare data: give some initial stock to rice
	itemID := "item-rice"
	err := s.db.Model(&inventory.Stock{}).
		Where("item_id = ? AND branch_id = ?", itemID, s.branchID).
		Update("quantity", 100).Error
	s.NoError(err)

	// 2. Create a distribution order
	schoolID := uuid.New().String()
	// Quick seed a school
	s.db.Create(&distribution.School{ID: schoolID, Name: "SDN 01 Jakarta", BranchID: s.branchID})

	order := &distribution.DistributionOrder{
		ID:           uuid.New().String(),
		OrderNumber:  "DO-2023-0001",
		SchoolID:     schoolID,
		BranchID:     s.branchID,
		Status:       distribution.StatusPending,
		Items: []distribution.DistributionOrderItem{
			{ID: uuid.New().String(), ItemID: itemID, Quantity: 10},
		},
	}
	err = s.db.Create(order).Error
	s.NoError(err)

	// 3. EXECUTE: Ship the order
	err = s.distSvc.ShipDistributionOrder(ctx, order.ID, s.testUser.ID)
	s.NoError(err)

	// 4. VERIFY: Stock should be deducted (100 - 10 = 90)
	var stock inventory.Stock
	err = s.db.Where("item_id = ? AND branch_id = ?", itemID, s.branchID).First(&stock).Error
	s.NoError(err)
	assert.Equal(s.T(), 90.0, stock.Quantity)

	// 5. VERIFY: Order status should be SHIPPED
	var updatedOrder distribution.DistributionOrder
	err = s.db.First(&updatedOrder, "id = ?", order.ID).Error
	s.NoError(err)
	assert.Equal(s.T(), distribution.StatusShipped, updatedOrder.Status)
}

func TestDistributionDBFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	suite.Run(t, new(DistributionDBTestSuite))
}
