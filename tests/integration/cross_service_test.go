package integration

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/internal/domain/source"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
	"github.com/faizalnurrozi/mbg-project/pkg/testutil"
	accountingproto "github.com/faizalnurrozi/mbg-project/proto/accounting"
)

const bufSize2 = 1024 * 1024

type CrossServiceSuite struct {
	suite.Suite
	lis           *bufconn.Listener
	conn          *grpc.ClientConn
	accountingSvc accounting.Service
	sourceSvc     source.Service
	inventorySvc  inventory.Service
	db            *gorm.DB
	server        *grpc.Server
}

func (s *CrossServiceSuite) SetupSuite() {
	s.lis = bufconn.Listen(bufSize2)
	server := grpc.NewServer()

	db, _, err := testutil.SetupTestDBWithName("cross-service-db")
	s.Require().NoError(err)
	s.db = db

	// Run migrations
	err = testutil.MigrateSchemas(db,
		&accounting.Account{},
		&accounting.JournalEntry{},
		&accounting.JournalItem{},
		&source.Supplier{},
		&source.ProcurementOrder{},
		&source.ProcurementOrderItem{},
		&inventory.Category{},
		&inventory.Item{},
		&inventory.Stock{},
		&inventory.StockMovement{},
	)
	s.Require().NoError(err)

	log := logger.NewDefaultLogger()

	// 1. Setup Accounting Service and register gRPC handler
	accountingRepo := accounting.NewRepository(s.db)
	s.accountingSvc = accounting.NewService(accountingRepo, nil, log)
	accountingproto.RegisterAccountingServiceServer(server, accounting.NewGRPCHandler(s.accountingSvc))

	s.server = server
	go func() {
		if err := s.server.Serve(s.lis); err != nil && err != grpc.ErrServerStopped {
			// Don't panic, just log if it's not a normal stop
			log.Error(context.Background(), "gRPC server error", "error", err)
		}
	}()

	// 2. Setup gRPC connection to the Accounting server
	conn, err := grpc.DialContext(context.Background(), "bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return s.lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	s.Require().NoError(err)
	s.conn = conn

	// 3. Create a gRPC client for Accounting
	grpcAccountingClient := accounting.NewGRPCClient(s.conn)

	// 4. Setup Source Service using the gRPC Accounting client
	invRepo := inventory.NewRepository(s.db)
	s.inventorySvc = inventory.NewService(invRepo, nil, log)
	
	sourceRepo := source.NewRepository(s.db)
	s.sourceSvc = source.NewService(sourceRepo, s.inventorySvc, grpcAccountingClient, nil, log)
}

func (s *CrossServiceSuite) TearDownSuite() {
	s.conn.Close()
	s.server.Stop()
	s.lis.Close()
}

func (s *CrossServiceSuite) TestCrossServiceJournaling() {
	ctx := context.Background()
	userID := "test-user"
	branchID := "BRANCH-001"

	// Seed data
	err := testutil.SeedAccounts(s.db)
	s.Require().NoError(err)
	
	// Ensure IDs match what service expects (uppercase in service)
	s.db.Model(&accounting.Account{}).Where("id = ?", "acc-inv").Update("id", "ACC-INV")
	s.db.Model(&accounting.Account{}).Where("id = ?", "acc-ap").Update("id", "ACC-AP")

	items, err := testutil.SeedInventory(s.db, branchID)
	s.Require().NoError(err)
	
	supplier, err := testutil.SeedSupplier(s.db)
	s.Require().NoError(err)

	// 1. Create a procurement order
	orderInput := source.CreateProcurementOrderInput{
		SupplierID: supplier.ID,
		BranchID:   branchID,
		OrderDate:  time.Now(),
		Items: []source.ProcurementOrderItemInput{
			{ItemID: items[0].ID, Quantity: 10, UnitPrice: 1000},
		},
	}
	order, err := s.sourceSvc.CreateProcurementOrder(ctx, orderInput, userID)
	s.Require().NoError(err)
	s.Equal(10000.0, order.TotalAmount)

	// 2. Receive the order (this should trigger gRPC call to Accounting)
	err = s.sourceSvc.ReceiveProcurementOrder(ctx, order.ID, userID)
	s.Require().NoError(err)

	// 3. Verify that a journal entry was created in the Accounting system
	var entry accounting.JournalEntry
	err = s.db.Where("reference_number = ?", order.OrderNumber).Preload("Items").First(&entry).Error
	s.Require().NoError(err)
	s.Equal("SOURCE", entry.SourceDomain)
	s.Equal(order.ID, entry.SourceID)
	s.Len(entry.Items, 2)

	var foundDebit, foundCredit bool
	for _, item := range entry.Items {
		if item.AccountID == "ACC-INV" && item.Debit == 10000 {
			foundDebit = true
		}
		if item.AccountID == "ACC-AP" && item.Credit == 10000 {
			foundCredit = true
		}
	}
	s.True(foundDebit, "Debit entry not found for ACC-INV")
	s.True(foundCredit, "Credit entry not found for ACC-AP")
}

func TestCrossServiceIntegration(t *testing.T) {
	suite.Run(t, new(CrossServiceSuite))
}
