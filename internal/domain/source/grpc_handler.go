package source

import (
	"context"
	"time"

	"github.com/faizalnurrozi/mbg-project/proto/source"
)

type grpcHandler struct {
	source.UnimplementedSourceServiceServer
	service Service
}

func NewGRPCHandler(service Service) source.SourceServiceServer {
	return &grpcHandler{
		service: service,
	}
}

func (h *grpcHandler) CreateSupplier(ctx context.Context, req *source.CreateSupplierRequest) (*source.SupplierResponse, error) {
	input := CreateSupplierInput{
		Name:          req.Name,
		ContactPerson: req.ContactPerson,
		Email:         req.Email,
		Phone:         req.Phone,
		Address:       req.Address,
	}
	
	supp, err := h.service.CreateSupplier(ctx, input)
	if err != nil {
		return nil, err
	}
	
	return &source.SupplierResponse{
		Id:   supp.ID,
		Name: supp.Name,
	}, nil
}

func (h *grpcHandler) CreateProcurementOrder(ctx context.Context, req *source.CreateProcurementOrderRequest) (*source.ProcurementOrderResponse, error) {
	orderDate, err := time.Parse(time.RFC3339, req.OrderDate)
	if err != nil {
		orderDate = time.Now()
	}
	
	input := CreateProcurementOrderInput{
		SupplierID: req.SupplierId,
		BranchID:   req.BranchId,
		OrderDate:  orderDate,
		Notes:      req.Notes,
		Items:      make([]ProcurementOrderItemInput, 0),
	}
	
	for _, item := range req.Items {
		input.Items = append(input.Items, ProcurementOrderItemInput{
			ItemID:    item.ItemId,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}
	
	order, err := h.service.CreateProcurementOrder(ctx, input, req.UserId)
	if err != nil {
		return nil, err
	}
	
	return &source.ProcurementOrderResponse{
		Id:          order.ID,
		OrderNumber: order.OrderNumber,
		Status:      string(order.Status),
	}, nil
}

func (h *grpcHandler) ReceiveProcurementOrder(ctx context.Context, req *source.ReceiveProcurementOrderRequest) (*source.ProcurementOrderResponse, error) {
	err := h.service.ReceiveProcurementOrder(ctx, req.OrderId, req.UserId)
	if err != nil {
		return nil, err
	}
	
	// We might want to fetch the updated order here if the response needs it
	return &source.ProcurementOrderResponse{
		Id:     req.OrderId,
		Status: string(StatusReceived),
	}, nil
}
