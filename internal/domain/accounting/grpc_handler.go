package accounting

import (
	"context"
	"time"

	"github.com/faizalnurrozi/mbg-project/proto/accounting"
)

type grpcHandler struct {
	accounting.UnimplementedAccountingServiceServer
	service Service
}

func NewGRPCHandler(service Service) accounting.AccountingServiceServer {
	return &grpcHandler{
		service: service,
	}
}

func (h *grpcHandler) CreateAccount(ctx context.Context, req *accounting.CreateAccountRequest) (*accounting.AccountResponse, error) {
	input := CreateAccountInput{
		Code:        req.Code,
		Name:        req.Name,
		Type:        AccountType(req.Type),
		ParentID:    req.ParentId,
		Description: req.Description,
	}
	
	acc, err := h.service.CreateAccount(ctx, input)
	if err != nil {
		return nil, err
	}
	
	return &accounting.AccountResponse{
		Id:   acc.ID,
		Code: acc.Code,
		Name: acc.Name,
	}, nil
}

func (h *grpcHandler) CreateJournalEntry(ctx context.Context, req *accounting.CreateJournalEntryRequest) (*accounting.JournalEntryResponse, error) {
	entryDate, err := time.Parse(time.RFC3339, req.EntryDate)
	if err != nil {
		entryDate = time.Now()
	}
	
	input := CreateJournalEntryInput{
		EntryDate:       entryDate,
		ReferenceNumber: req.ReferenceNumber,
		Description:     req.Description,
		SourceDomain:    req.SourceDomain,
		SourceID:        req.SourceId,
		Items:           make([]JournalItemInput, 0),
	}
	
	for _, item := range req.Items {
		input.Items = append(input.Items, JournalItemInput{
			AccountID:   item.AccountId,
			Description: item.Description,
			Debit:       item.Debit,
			Credit:      item.Credit,
		})
	}
	
	entry, err := h.service.CreateJournalEntry(ctx, input, req.UserId)
	if err != nil {
		return nil, err
	}
	
	return &accounting.JournalEntryResponse{
		Id:              entry.ID,
		ReferenceNumber: entry.ReferenceNumber,
		Status:          string(entry.Status),
	}, nil
}

func (h *grpcHandler) PostJournalEntry(ctx context.Context, req *accounting.PostJournalEntryRequest) (*accounting.PostJournalEntryResponse, error) {
	err := h.service.PostJournalEntry(ctx, req.Id)
	if err != nil {
		return &accounting.PostJournalEntryResponse{Success: false}, err
	}
	
	return &accounting.PostJournalEntryResponse{Success: true}, nil
}
