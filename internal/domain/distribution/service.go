package distribution

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Service defines the interface for distribution management
type Service interface {
	// School operations
	CreateSchool(ctx context.Context, input CreateSchoolInput) (*School, error)
	ListSchools(ctx context.Context, filter SchoolFilter, page, pageSize int) ([]*School, int64, error)
	GetSchool(ctx context.Context, id string) (*School, error)
	UpdateSchool(ctx context.Context, id string, input CreateSchoolInput) (*School, error)

	// Distribution Order operations
	CreateDistributionOrder(ctx context.Context, input CreateDistributionOrderInput, userID string) (*DistributionOrder, error)
	GetDistributionOrder(ctx context.Context, id string) (*DistributionOrder, error)
	ListDistributionOrders(ctx context.Context, filter DistributionFilter, page, pageSize int) ([]*DistributionOrder, int64, error)
	ShipDistributionOrder(ctx context.Context, id string, userID string) error
	DeliverDistributionOrder(ctx context.Context, id string, userID string) error
	CancelDistributionOrder(ctx context.Context, id string, userID string) error
}

type serviceImpl struct {
	repo         Repository
	inventorySvc inventory.Service
	cache        *cache.Cache
	logger       logger.Logger
}

func NewService(repo Repository, inventorySvc inventory.Service, cache *cache.Cache, logger logger.Logger) Service {
	return &serviceImpl{
		repo:         repo,
		inventorySvc: inventorySvc,
		cache:        cache,
		logger:       logger,
	}
}

func (s *serviceImpl) CreateSchool(ctx context.Context, input CreateSchoolInput) (*School, error) {
	// Check NPSN uniqueness
	if _, err := s.repo.FindSchoolByNPSN(ctx, input.NPSN); err == nil {
		return nil, common.ConflictError("School with this NPSN already exists")
	}

	school := &School{
		ID:            uuid.New().String(),
		Name:          input.Name,
		NPSN:          input.NPSN,
		ContactPerson: input.ContactPerson,
		Phone:         input.Phone,
		Email:         input.Email,
		Address:       input.Address,
		IsActive:      true,
	}
	if err := s.repo.CreateSchool(ctx, school); err != nil {
		return nil, common.InternalError("failed to create school", err)
	}
	return school, nil
}

func (s *serviceImpl) ListSchools(ctx context.Context, filter SchoolFilter, page, pageSize int) ([]*School, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 { params.Page = page }
	if pageSize > 0 { params.PageSize = pageSize }
	return s.repo.ListSchools(ctx, filter, params)
}

func (s *serviceImpl) GetSchool(ctx context.Context, id string) (*School, error) {
	return s.repo.FindSchoolByID(ctx, id)
}

func (s *serviceImpl) UpdateSchool(ctx context.Context, id string, input CreateSchoolInput) (*School, error) {
	school, err := s.repo.FindSchoolByID(ctx, id)
	if err != nil { return nil, err }
	
	school.Name = input.Name
	school.NPSN = input.NPSN
	school.ContactPerson = input.ContactPerson
	school.Phone = input.Phone
	school.Email = input.Email
	school.Address = input.Address

	if err := s.repo.UpdateSchool(ctx, school); err != nil {
		return nil, common.InternalError("failed to update school", err)
	}
	return school, nil
}

func (s *serviceImpl) CreateDistributionOrder(ctx context.Context, input CreateDistributionOrderInput, userID string) (*DistributionOrder, error) {
	// Generate unique order number (MBG-DO-TIMESTAMP-RANDOM)
	orderNumber := fmt.Sprintf("DO-%s-%s", time.Now().Format("20060102"), uuid.New().String()[:8])
	
	order := &DistributionOrder{
		ID:           uuid.New().String(),
		OrderNumber:  orderNumber,
		SchoolID:     input.SchoolID,
		BranchID:     input.BranchID,
		Status:       StatusPending,
		OrderDate:    input.OrderDate,
		Notes:        input.Notes,
		CreatedBy:    userID,
		Items:        make([]DistributionOrderItem, 0),
	}

	for _, itemInput := range input.Items {
		order.Items = append(order.Items, DistributionOrderItem{
			ID:      uuid.New().String(),
			OrderID: order.ID,
			ItemID:  itemInput.ItemID,
			Quantity: itemInput.Quantity,
		})
	}

	if err := s.repo.CreateDistributionOrder(ctx, order); err != nil {
		return nil, common.InternalError("failed to create distribution order", err)
	}
	return order, nil
}

func (s *serviceImpl) GetDistributionOrder(ctx context.Context, id string) (*DistributionOrder, error) {
	return s.repo.FindDistributionOrderByID(ctx, id)
}

func (s *serviceImpl) ListDistributionOrders(ctx context.Context, filter DistributionFilter, page, pageSize int) ([]*DistributionOrder, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 { params.Page = page }
	if pageSize > 0 { params.PageSize = pageSize }
	return s.repo.ListDistributionOrders(ctx, filter, params)
}

func (s *serviceImpl) ShipDistributionOrder(ctx context.Context, id string, userID string) error {
	return s.repo.Transaction(ctx, func(txCtx context.Context) error {
		order, err := s.repo.FindDistributionOrderByID(txCtx, id)
		if err != nil { return err }
		if order.Status != StatusPending {
			return common.ValidationError("only pending orders can be shipped", "status")
		}

		// Update order status
		now := time.Now()
		order.Status = StatusShipped
		order.ShippedDate = &now
		if err := s.repo.UpdateDistributionOrder(txCtx, order); err != nil { return err }

		// Trigger inventory update for each item (Deduct stock from branch)
		for _, item := range order.Items {
			movement := inventory.RecordMovementInput{
				ItemID:         item.ItemID,
				SourceBranchID: &order.BranchID,
				Type:           inventory.MovementTypeOut,
				Quantity:       item.Quantity,
				ReferenceID:    order.OrderNumber,
				Notes:          "Shipped to school",
			}
			if err := s.inventorySvc.RecordMovement(txCtx, movement, userID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *serviceImpl) DeliverDistributionOrder(ctx context.Context, id string, userID string) error {
	order, err := s.repo.FindDistributionOrderByID(ctx, id)
	if err != nil { return err }
	if order.Status != StatusShipped {
		return common.ValidationError("only shipped orders can be marked as delivered", "status")
	}

	now := time.Now()
	order.Status = StatusDelivered
	order.DeliveredDate = &now
	return s.repo.UpdateDistributionOrder(ctx, order)
}

func (s *serviceImpl) CancelDistributionOrder(ctx context.Context, id string, userID string) error {
	order, err := s.repo.FindDistributionOrderByID(ctx, id)
	if err != nil { return err }
	if order.Status != StatusPending {
		return common.ValidationError("cannot cancel an order that is already shipped or delivered", "status")
	}
	order.Status = StatusCancelled
	return s.repo.UpdateDistributionOrder(ctx, order)
}
