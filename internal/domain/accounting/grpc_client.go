package accounting

import (
	"context"
	"time"

	"github.com/faizalnurrozi/mbg-project/proto/accounting"
	"google.golang.org/grpc"
)

type grpcClient struct {
	client accounting.AccountingServiceClient
}

// NewGRPCClient creates a new gRPC client for the accounting service
func NewGRPCClient(conn *grpc.ClientConn) Service {
	return &grpcClient{
		client: accounting.NewAccountingServiceClient(conn),
	}
}

func (c *grpcClient) CreateAccount(ctx context.Context, input CreateAccountInput) (*Account, error) {
	req := &accounting.CreateAccountRequest{
		Code:        input.Code,
		Name:        input.Name,
		Type:        string(input.Type),
		Description: input.Description,
	}
    if input.ParentID != nil {
        req.ParentId = input.ParentID
    }
	
	resp, err := c.client.CreateAccount(ctx, req)
	if err != nil {
		return nil, err
	}
	
	return &Account{
		ID:   resp.Id,
		Code: resp.Code,
		Name: resp.Name,
	}, nil
}

func (c *grpcClient) CreateJournalEntry(ctx context.Context, input CreateJournalEntryInput, userID string) (*JournalEntry, error) {
	protoItems := make([]*accounting.JournalItem, len(input.Items))
	for i, item := range input.Items {
		protoItems[i] = &accounting.JournalItem{
			AccountId:   item.AccountID,
			Description: item.Description,
			Debit:       item.Debit,
			Credit:      item.Credit,
		}
	}

	req := &accounting.CreateJournalEntryRequest{
		EntryDate:       input.EntryDate.Format(time.RFC3339),
		ReferenceNumber: input.ReferenceNumber,
		Description:     input.Description,
		SourceDomain:    input.SourceDomain,
		SourceId:        input.SourceID,
		UserId:          userID,
		Items:           protoItems,
	}

	resp, err := c.client.CreateJournalEntry(ctx, req)
	if err != nil {
		return nil, err
	}

	return &JournalEntry{
		ID:              resp.Id,
		ReferenceNumber: resp.ReferenceNumber,
		Status:          JournalStatus(resp.Status),
	}, nil
}

func (c *grpcClient) ListAccounts(ctx context.Context, filter AccountFilter) ([]*Account, error) { return nil, nil }
func (c *grpcClient) GetAccount(ctx context.Context, id string) (*Account, error) { return nil, nil }
func (c *grpcClient) PostJournalEntry(ctx context.Context, id string) error {
    _, err := c.client.PostJournalEntry(ctx, &accounting.PostJournalEntryRequest{Id: id})
    return err
}
func (c *grpcClient) GetJournalEntry(ctx context.Context, id string) (*JournalEntry, error) { return nil, nil }
func (c *grpcClient) ListJournalEntries(ctx context.Context, filter JournalFilter, page, pageSize int) ([]*JournalEntry, int64, error) { return nil, 0, nil }
func (c *grpcClient) GetBalanceSheet(ctx context.Context, date time.Time) ([]BalanceSnapshot, error) { return nil, nil }
