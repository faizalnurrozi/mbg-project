package source

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Service defines the interface for source management
type Service interface {
	// Supplier operations
	CreateSupplier(ctx context.Context, input CreateSupplierInput) (*Supplier, error)
	ListSuppliers(ctx context.Context, filter SupplierFilter, page, pageSize int) ([]*Supplier, int64, error)
	GetSupplier(ctx context.Context, id string) (*Supplier, error)
	UpdateSupplier(ctx context.Context, id string, input CreateSupplierInput) (*Supplier, error)

	// Procurement Order operations
	CreateProcurementOrder(ctx context.Context, input CreateProcurementOrderInput, userID string) (*ProcurementOrder, error)
	GetProcurementOrder(ctx context.Context, id string) (*ProcurementOrder, error)
	ListProcurementOrders(ctx context.Context, filter ProcurementFilter, page, pageSize int) ([]*ProcurementOrder, int64, error)
	ReceiveProcurementOrder(ctx context.Context, id string, userID string) error
	CancelProcurementOrder(ctx context.Context, id string, userID string) error
}

type serviceImpl struct {
	repo         Repository
	inventorySvc inventory.Service
	accountingSvc accounting.Service
	cache        *cache.Cache
	logger       logger.Logger
}

func NewService(repo Repository, inventorySvc inventory.Service, accountingSvc accounting.Service, cache *cache.Cache, logger logger.Logger) Service {
	return &serviceImpl{
		repo:         repo,
		inventorySvc: inventorySvc,
		accountingSvc: accountingSvc,
		cache:        cache,
		logger:       logger,
	}
}

func (s *serviceImpl) CreateSupplier(ctx context.Context, input CreateSupplierInput) (*Supplier, error) {
	supplier := &Supplier{
		ID:            uuid.New().String(),
		Name:          input.Name,
		ContactPerson: input.ContactPerson,
		Email:         input.Email,
		Phone:         input.Phone,
		Address:       input.Address,
		IsActive:      true,
	}
	if err := s.repo.CreateSupplier(ctx, supplier); err != nil {
		return nil, common.InternalError("failed to create supplier", err)
	}
	return supplier, nil
}

func (s *serviceImpl) ListSuppliers(ctx context.Context, filter SupplierFilter, page, pageSize int) ([]*Supplier, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 { params.Page = page }
	if pageSize > 0 { params.PageSize = pageSize }
	return s.repo.ListSuppliers(ctx, filter, params)
}

func (s *serviceImpl) GetSupplier(ctx context.Context, id string) (*Supplier, error) {
	return s.repo.FindSupplierByID(ctx, id)
}

func (s *serviceImpl) UpdateSupplier(ctx context.Context, id string, input CreateSupplierInput) (*Supplier, error) {
	supplier, err := s.repo.FindSupplierByID(ctx, id)
	if err != nil { return nil, err }
	
	supplier.Name = input.Name
	supplier.ContactPerson = input.ContactPerson
	supplier.Email = input.Email
	supplier.Phone = input.Phone
	supplier.Address = input.Address

	if err := s.repo.UpdateSupplier(ctx, supplier); err != nil {
		return nil, common.InternalError("failed to update supplier", err)
	}
	return supplier, nil
}

func (s *serviceImpl) CreateProcurementOrder(ctx context.Context, input CreateProcurementOrderInput, userID string) (*ProcurementOrder, error) {
	// Generate unique order number (MBG-PO-TIMESTAMP-RANDOM)
	orderNumber := fmt.Sprintf("PO-%s-%s", time.Now().Format("20060102"), uuid.New().String()[:8])
	
	order := &ProcurementOrder{
		ID:           uuid.New().String(),
		OrderNumber:  orderNumber,
		SupplierID:   input.SupplierID,
		BranchID:     input.BranchID,
		Status:       StatusPending,
		OrderDate:    input.OrderDate,
		ExpectedDate: input.ExpectedDate,
		Notes:        input.Notes,
		CreatedBy:    userID,
		TotalAmount:  0,
		Items:        make([]ProcurementOrderItem, 0),
	}

	for _, itemInput := range input.Items {
		totalPrice := itemInput.Quantity * itemInput.UnitPrice
		order.Items = append(order.Items, ProcurementOrderItem{
			ID:         uuid.New().String(),
			OrderID:    order.ID,
			ItemID:     itemInput.ItemID,
			Quantity:   itemInput.Quantity,
			UnitPrice:  itemInput.UnitPrice,
			TotalPrice: totalPrice,
		})
		order.TotalAmount += totalPrice
	}

	if err := s.repo.CreateProcurementOrder(ctx, order); err != nil {
		return nil, common.InternalError("failed to create procurement order", err)
	}
	return order, nil
}

func (s *serviceImpl) GetProcurementOrder(ctx context.Context, id string) (*ProcurementOrder, error) {
	return s.repo.FindProcurementOrderByID(ctx, id)
}

func (s *serviceImpl) ListProcurementOrders(ctx context.Context, filter ProcurementFilter, page, pageSize int) ([]*ProcurementOrder, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 { params.Page = page }
	if pageSize > 0 { params.PageSize = pageSize }
	return s.repo.ListProcurementOrders(ctx, filter, params)
}

func (s *serviceImpl) ReceiveProcurementOrder(ctx context.Context, id string, userID string) error {
	var order *ProcurementOrder
	err := s.repo.Transaction(ctx, func(txCtx context.Context) error {
		var err error
		order, err = s.repo.FindProcurementOrderByID(txCtx, id)
		if err != nil { return err }
		if order.Status != StatusPending && order.Status != StatusOrdered {
			return common.ValidationError("only pending or ordered orders can be received", "status")
		}

		// Update order status
		now := time.Now()
		order.Status = StatusReceived
		order.ReceivedDate = &now
		if err := s.repo.UpdateProcurementOrder(txCtx, order); err != nil { return err }

		// Trigger inventory update for each item
		for _, item := range order.Items {
			movement := inventory.RecordMovementInput{
				ItemID:       item.ItemID,
				DestBranchID: &order.BranchID,
				Type:         inventory.MovementTypeIn,
				Quantity:     item.Quantity,
				ReferenceID:  order.OrderNumber,
				Notes:        "Received from procurement",
			}
			if err := s.inventorySvc.RecordMovement(txCtx, movement, userID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil { return err }

	// Auto-journaling: Record procurement receipt in ledger
	// Debit: Inventory (Asset), Credit: Accounts Payable (Liability)
	journalInput := accounting.CreateJournalEntryInput{
		EntryDate:       time.Now(),
		ReferenceNumber: order.OrderNumber,
		Description:     fmt.Sprintf("Procurement receipt from supplier %s", order.SupplierID),
		SourceDomain:    "SOURCE",
		SourceID:        order.ID,
		Items: []accounting.JournalItemInput{
			{AccountID: "ACC-INV", Debit: order.TotalAmount, Credit: 0, Description: "Increase in inventory"},
			{AccountID: "ACC-AP", Debit: 0, Credit: order.TotalAmount, Description: "Accounts payable to supplier"},
		},
	}
	
	if _, err := s.accountingSvc.CreateJournalEntry(ctx, journalInput, userID); err != nil {
		s.logger.Error(ctx, "Failed to create auto-journal entry", "error", err, "order_id", order.ID)
		// We log the error but don't fail the order receipt as it's already committed
		// In a real system, you'd retry or use an asynchronous worker
	}

	return nil
}

func (s *serviceImpl) CancelProcurementOrder(ctx context.Context, id string, userID string) error {
	order, err := s.repo.FindProcurementOrderByID(ctx, id)
	if err != nil { return err }
	if order.Status != StatusPending && order.Status != StatusOrdered {
		return common.ValidationError("cannot cancel an order that is already processed", "status")
	}
	order.Status = StatusCancelled
	return s.repo.UpdateProcurementOrder(ctx, order)
}
