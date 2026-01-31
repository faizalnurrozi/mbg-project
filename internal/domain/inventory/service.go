package inventory

import (
	"context"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Service defines the interface for inventory management
type Service interface {
	CreateCategory(ctx context.Context, input CreateCategoryInput) (*Category, error)
	ListCategories(ctx context.Context) ([]*Category, error)

	CreateItem(ctx context.Context, input CreateItemInput) (*Item, error)
	ListItems(ctx context.Context, filter ItemFilter, page, pageSize int) ([]*Item, int64, error)
	GetItem(ctx context.Context, id string) (*Item, error)

	RecordMovement(ctx context.Context, input RecordMovementInput, userID string) error
	GetStockLevel(ctx context.Context, itemID, branchID string) (float64, error)
	ListBranchStock(ctx context.Context, branchID string, page, pageSize int) ([]*Stock, int64, error)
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

func (s *serviceImpl) CreateCategory(ctx context.Context, input CreateCategoryInput) (*Category, error) {
	cat := &Category{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Description: input.Description,
		ParentID:    input.ParentID,
	}
	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, common.InternalError("failed to create category", err)
	}
	return cat, nil
}

func (s *serviceImpl) ListCategories(ctx context.Context) ([]*Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *serviceImpl) CreateItem(ctx context.Context, input CreateItemInput) (*Item, error) {
	// Check SKU uniqueness
	if _, err := s.repo.FindItemBySKU(ctx, input.SKU); err == nil {
		return nil, common.ConflictError("SKU already exists")
	}

	item := &Item{
		ID:          uuid.New().String(),
		SKU:         input.SKU,
		Name:        input.Name,
		Description: input.Description,
		UOM:         input.UOM,
		CategoryID:  input.CategoryID,
		IsActive:    true,
	}
	if err := s.repo.CreateItem(ctx, item); err != nil {
		return nil, common.InternalError("failed to create item", err)
	}
	return item, nil
}

func (s *serviceImpl) ListItems(ctx context.Context, filter ItemFilter, page, pageSize int) ([]*Item, int64, error) {
	params := repository.DefaultPagination()
	if page > 0 {
		params.Page = page
	}
	if pageSize > 0 {
		params.PageSize = pageSize
	}

	return s.repo.ListItems(ctx, filter, params)
}

func (s *serviceImpl) GetItem(ctx context.Context, id string) (*Item, error) {
	item, err := s.repo.FindItemByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("item", id)
		}
		return nil, err
	}
	return item, nil
}

func (s *serviceImpl) RecordMovement(ctx context.Context, input RecordMovementInput, userID string) error {
	return s.repo.Transaction(ctx, func(txCtx context.Context) error {
		// Verify item exists
		if _, err := s.repo.FindItemByID(txCtx, input.ItemID); err != nil {
			return common.NotFoundError("item", input.ItemID)
		}

		var prevQty float64 = 0.0
		var branchID string

		// Handle movement logic based on type
		switch input.Type {
		case MovementTypeIn, MovementTypeAdjustment:
			if input.DestBranchID == nil {
				return common.ValidationError("destination branch required", "dest_branch_id")
			}
			branchID = *input.DestBranchID
			stock, err := s.repo.GetStock(txCtx, input.ItemID, branchID)
			if err != nil && err != common.ErrNotFound {
				return err
			}

			if stock == nil {
				stock = &Stock{
					ID:       uuid.New().String(),
					ItemID:   input.ItemID,
					BranchID: branchID,
					Quantity: 0,
				}
				if err := s.repo.CreateStock(txCtx, stock); err != nil {
					return err
				}
			}
			prevQty = stock.Quantity
			if input.Type == MovementTypeIn {
				stock.Quantity += input.Quantity
			} else {
				stock.Quantity = input.Quantity
			}
			if err := s.repo.UpdateStock(txCtx, stock); err != nil {
				return err
			}

		case MovementTypeOut:
			if input.SourceBranchID == nil {
				return common.ValidationError("source branch required", "source_branch_id")
			}
			branchID = *input.SourceBranchID
			stock, err := s.repo.GetStock(txCtx, input.ItemID, branchID)
			if err != nil {
				return common.NotFoundError("stock", branchID)
			}
			if stock.Quantity < input.Quantity {
				return common.ValidationError("insufficient stock", "quantity")
			}
			prevQty = stock.Quantity
			stock.Quantity -= input.Quantity
			if err := s.repo.UpdateStock(txCtx, stock); err != nil {
				return err
			}

		case MovementTypeTransfer:
			if input.SourceBranchID == nil || input.DestBranchID == nil {
				return common.ValidationError("source and destination branches required", "branches")
			}
			// From Source
			srcStock, err := s.repo.GetStock(txCtx, input.ItemID, *input.SourceBranchID)
			if err != nil {
				return common.NotFoundError("source stock", *input.SourceBranchID)
			}
			if srcStock.Quantity < input.Quantity {
				return common.ValidationError("insufficient stock at source", "quantity")
			}

			// To Destination
			destStock, err := s.repo.GetStock(txCtx, input.ItemID, *input.DestBranchID)
			if err != nil && err != common.ErrNotFound {
				return err
			}
			if destStock == nil {
				destStock = &Stock{
					ID:       uuid.New().String(),
					ItemID:   input.ItemID,
					BranchID: *input.DestBranchID,
					Quantity: 0,
				}
				if err := s.repo.CreateStock(txCtx, destStock); err != nil {
					return err
				}
			}

			prevQty = srcStock.Quantity
			srcStock.Quantity -= input.Quantity
			destStock.Quantity += input.Quantity

			if err := s.repo.UpdateStock(txCtx, srcStock); err != nil {
				return err
			}
			if err := s.repo.UpdateStock(txCtx, destStock); err != nil {
				return err
			}
		}

		// Create movement record
		movement := &StockMovement{
			ID:               uuid.New().String(),
			ItemID:           input.ItemID,
			SourceBranchID:   input.SourceBranchID,
			DestBranchID:     input.DestBranchID,
			Type:             input.Type,
			Quantity:         input.Quantity,
			PreviousQuantity: prevQty,
			ReferenceID:      input.ReferenceID,
			Notes:            input.Notes,
			UserID:           userID,
		}
		return s.repo.CreateMovement(txCtx, movement)
	})
}

func (s *serviceImpl) GetStockLevel(ctx context.Context, itemID, branchID string) (float64, error) {
	stock, err := s.repo.GetStock(ctx, itemID, branchID)
	if err != nil {
		if err == common.ErrNotFound { return 0, nil }
		return 0, err
	}
	return stock.Quantity, nil
}

func (s *serviceImpl) ListBranchStock(ctx context.Context, branchID string, page, pageSize int) ([]*Stock, int64, error) {
	params := repository.PaginationParams{
		Page: page, PageSize: pageSize, OrderBy: "updated_at", SortDesc: true,
	}
	if params.Page <= 0 { params.Page = 1 }
	if params.PageSize <= 0 { params.PageSize = 20 }
	return s.repo.ListStock(ctx, branchID, params)
}
