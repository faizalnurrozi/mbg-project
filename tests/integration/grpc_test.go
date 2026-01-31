package integration

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/source"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
	"github.com/faizalnurrozi/mbg-project/pkg/testutil"
	inventoryproto "github.com/faizalnurrozi/mbg-project/proto/inventory"
	sourceproto "github.com/faizalnurrozi/mbg-project/proto/source"
)

const bufSize = 1024 * 1024

type GRPCTestSuite struct {
	suite.Suite
	lis      *bufconn.Listener
	conn     *grpc.ClientConn
	invSvc   inventory.Service
	sourceSvc source.Service
	server    *grpc.Server
}

func (s *GRPCTestSuite) SetupSuite() {
	s.lis = bufconn.Listen(bufSize)
	server := grpc.NewServer()

	db, _, err := testutil.SetupTestDBWithName("grpc-db")
	s.NoError(err)

	// Run migrations
	err = testutil.MigrateSchemas(db,
		&inventory.Category{},
		&inventory.Item{},
		&source.Supplier{},
	)
	s.NoError(err)

	log := logger.NewDefaultLogger()

	// Setup Inventory
	invRepo := inventory.NewRepository(db)
	s.invSvc = inventory.NewService(invRepo, nil, log)
	inventoryproto.RegisterInventoryServiceServer(server, inventory.NewGRPCHandler(s.invSvc))

	// Setup Source
	sourceRepo := source.NewRepository(db)
	s.sourceSvc = source.NewService(sourceRepo, s.invSvc, nil, nil, log)
	sourceproto.RegisterSourceServiceServer(server, source.NewGRPCHandler(s.sourceSvc))

	s.server = server
	go func() {
		if err := s.server.Serve(s.lis); err != nil && err != grpc.ErrServerStopped {
			log.Error(context.Background(), "gRPC server error", "error", err)
		}
	}()

	conn, err := grpc.DialContext(context.Background(), "bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return s.lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	s.Require().NoError(err)
	s.conn = conn
}

func (s *GRPCTestSuite) TearDownSuite() {
	s.conn.Close()
	s.server.Stop()
	s.lis.Close()
}

func (s *GRPCTestSuite) TestInventoryGRPC() {
	client := inventoryproto.NewInventoryServiceClient(s.conn)
	
	// Test CreateCategory
	req := &inventoryproto.CreateCategoryRequest{
		Name: "Test Category",
	}
	res, err := client.CreateCategory(context.Background(), req)
	s.Require().NoError(err)
	s.NotEmpty(res.Id)
	s.Equal("Test Category", res.Name)
}

func (s *GRPCTestSuite) TestSourceGRPC() {
	client := sourceproto.NewSourceServiceClient(s.conn)
	
	// Test CreateSupplier
	req := &sourceproto.CreateSupplierRequest{
		Name: "Test Supplier",
	}
	res, err := client.CreateSupplier(context.Background(), req)
	s.Require().NoError(err)
	s.NotEmpty(res.Id)
	s.Equal("Test Supplier", res.Name)
}

func TestGRPCIntegration(t *testing.T) {
	suite.Run(t, new(GRPCTestSuite))
}
