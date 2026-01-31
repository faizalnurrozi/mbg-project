package inventory

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/proto/inventory"
)

type grpcHandler struct {
	inventory.UnimplementedInventoryServiceServer
	service Service
}

func NewGRPCHandler(service Service) inventory.InventoryServiceServer {
	return &grpcHandler{
		service: service,
	}
}

func (h *grpcHandler) CreateCategory(ctx context.Context, req *inventory.CreateCategoryRequest) (*inventory.CategoryResponse, error) {
	input := CreateCategoryInput{
		Name:        req.Name,
		Description: req.Description,
		ParentID:    req.ParentId,
	}
	
	cat, err := h.service.CreateCategory(ctx, input)
	if err != nil {
		return nil, err
	}
	
	return &inventory.CategoryResponse{
		Id:          cat.ID,
		Name:        cat.Name,
		Description: cat.Description,
	}, nil
}

func (h *grpcHandler) CreateItem(ctx context.Context, req *inventory.CreateItemRequest) (*inventory.ItemResponse, error) {
	input := CreateItemInput{
		SKU:         req.Sku,
		Name:        req.Name,
		Description: req.Description,
		UOM:         req.Uom,
		CategoryID:  req.CategoryId,
	}
	
	item, err := h.service.CreateItem(ctx, input)
	if err != nil {
		return nil, err
	}
	
	return &inventory.ItemResponse{
		Id:   item.ID,
		Sku:  item.SKU,
		Name: item.Name,
		Uom:  item.UOM,
	}, nil
}

func (h *grpcHandler) RecordMovement(ctx context.Context, req *inventory.RecordMovementRequest) (*inventory.MovementResponse, error) {
	input := RecordMovementInput{
		ItemID:         req.ItemId,
		SourceBranchID: req.SourceBranchId,
		DestBranchID:   req.DestBranchId,
		Type:           MovementType(req.Type),
		Quantity:       req.Quantity,
		ReferenceID:    req.ReferenceId,
		Notes:          req.Notes,
	}
	
	err := h.service.RecordMovement(ctx, input, req.UserId)
	if err != nil {
		return &inventory.MovementResponse{Success: false, Message: err.Error()}, nil
	}
	
	return &inventory.MovementResponse{Success: true, Message: "Success"}, nil
}

func (h *grpcHandler) GetStockLevel(ctx context.Context, req *inventory.GetStockLevelRequest) (*inventory.StockLevelResponse, error) {
	level, err := h.service.GetStockLevel(ctx, req.ItemId, req.BranchId)
	if err != nil {
		return nil, err
	}
	
	return &inventory.StockLevelResponse{
		Quantity: level,
	}, nil
}
