package source

import (
	"context"

	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

type repositoryImpl struct {
	repository.BaseRepository
}

func NewRepository(db *gorm.DB) Repository {
	return &repositoryImpl{
		BaseRepository: repository.NewBaseRepository(db),
	}
}

// Supplier operations
func (r *repositoryImpl) CreateSupplier(ctx context.Context, supplier *Supplier) error {
	return r.WithContext(ctx).Create(supplier).Error
}

func (r *repositoryImpl) UpdateSupplier(ctx context.Context, supplier *Supplier) error {
	return r.WithContext(ctx).Save(supplier).Error
}

func (r *repositoryImpl) DeleteSupplier(ctx context.Context, id string) error {
	return r.WithContext(ctx).Delete(&Supplier{}, "id = ?", id).Error
}

func (r *repositoryImpl) FindSupplierByID(ctx context.Context, id string) (*Supplier, error) {
	var supplier Supplier
	if err := r.WithContext(ctx).First(&supplier, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &supplier, nil
}

func (r *repositoryImpl) ListSuppliers(ctx context.Context, filter SupplierFilter, params repository.PaginationParams) ([]*Supplier, int64, error) {
	var suppliers []*Supplier
	var total int64

	query := r.WithContext(ctx).Model(&Supplier{})
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && *filter.Search != "" {
		s := "%" + *filter.Search + "%"
		query = query.Where("name LIKE ? OR contact_person LIKE ? OR email LIKE ?", s, s, s)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&suppliers).Error
	return suppliers, total, err
}

// Procurement Order operations
func (r *repositoryImpl) CreateProcurementOrder(ctx context.Context, order *ProcurementOrder) error {
	return r.WithContext(ctx).Create(order).Error
}

func (r *repositoryImpl) UpdateProcurementOrder(ctx context.Context, order *ProcurementOrder) error {
	return r.WithContext(ctx).Save(order).Error
}

func (r *repositoryImpl) FindProcurementOrderByID(ctx context.Context, id string) (*ProcurementOrder, error) {
	var order ProcurementOrder
	if err := r.WithContext(ctx).Preload("Items").Preload("Supplier").First(&order, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *repositoryImpl) FindProcurementOrderByNumber(ctx context.Context, number string) (*ProcurementOrder, error) {
	var order ProcurementOrder
	if err := r.WithContext(ctx).Preload("Items").Where("order_number = ?", number).First(&order).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *repositoryImpl) ListProcurementOrders(ctx context.Context, filter ProcurementFilter, params repository.PaginationParams) ([]*ProcurementOrder, int64, error) {
	var orders []*ProcurementOrder
	var total int64

	query := r.WithContext(ctx).Model(&ProcurementOrder{}).Preload("Supplier")
	if filter.SupplierID != nil {
		query = query.Where("supplier_id = ?", *filter.SupplierID)
	}
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.StartDate != nil {
		query = query.Where("order_date >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("order_date <= ?", *filter.EndDate)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&orders).Error
	return orders, total, err
}
