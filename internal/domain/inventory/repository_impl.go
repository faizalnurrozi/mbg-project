package inventory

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

// Item ops
func (r *repositoryImpl) CreateItem(ctx context.Context, item *Item) error {
	return r.WithContext(ctx).Create(item).Error
}

func (r *repositoryImpl) UpdateItem(ctx context.Context, item *Item) error {
	return r.WithContext(ctx).Save(item).Error
}

func (r *repositoryImpl) FindItemByID(ctx context.Context, id string) (*Item, error) {
	var item Item
	if err := r.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *repositoryImpl) FindItemBySKU(ctx context.Context, sku string) (*Item, error) {
	var item Item
	if err := r.WithContext(ctx).Where("sku = ?", sku).First(&item).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *repositoryImpl) ListItems(ctx context.Context, filter ItemFilter, params repository.PaginationParams) ([]*Item, int64, error) {
	var items []*Item
	var total int64

	query := r.WithContext(ctx).Model(&Item{})
	if filter.CategoryID != nil {
		query = query.Where("category_id = ?", *filter.CategoryID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && *filter.Search != "" {
		s := "%" + *filter.Search + "%"
		query = query.Where("sku LIKE ? OR name LIKE ?", s, s)
	}

	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&items).Error
	return items, total, err
}

// Category ops
func (r *repositoryImpl) CreateCategory(ctx context.Context, category *Category) error {
	return r.WithContext(ctx).Create(category).Error
}

func (r *repositoryImpl) FindCategoryByID(ctx context.Context, id string) (*Category, error) {
	var cat Category
	if err := r.WithContext(ctx).First(&cat, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &cat, nil
}

func (r *repositoryImpl) ListCategories(ctx context.Context) ([]*Category, error) {
	var categories []*Category
	err := r.WithContext(ctx).Order("name ASC").Find(&categories).Error
	return categories, err
}

// Stock ops
func (r *repositoryImpl) GetStock(ctx context.Context, itemID, branchID string) (*Stock, error) {
	var stock Stock
	if err := r.WithContext(ctx).Where("item_id = ? AND branch_id = ?", itemID, branchID).First(&stock).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, err
	}
	return &stock, nil
}

func (r *repositoryImpl) UpdateStock(ctx context.Context, stock *Stock) error {
	return r.WithContext(ctx).Save(stock).Error
}

func (r *repositoryImpl) CreateStock(ctx context.Context, stock *Stock) error {
	return r.WithContext(ctx).Create(stock).Error
}

func (r *repositoryImpl) ListStock(ctx context.Context, branchID string, params repository.PaginationParams) ([]*Stock, int64, error) {
	var stocks []*Stock
	var total int64
	query := r.WithContext(ctx).Model(&Stock{}).Where("branch_id = ?", branchID).Preload("Item")
	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&stocks).Error
	return stocks, total, err
}

// Movement ops
func (r *repositoryImpl) CreateMovement(ctx context.Context, movement *StockMovement) error {
	return r.WithContext(ctx).Create(movement).Error
}

func (r *repositoryImpl) ListMovements(ctx context.Context, itemID, branchID string, params repository.PaginationParams) ([]*StockMovement, int64, error) {
	var movements []*StockMovement
	var total int64
	query := r.WithContext(ctx).Model(&StockMovement{})
	if itemID != "" {
		query = query.Where("item_id = ?", itemID)
	}
	if branchID != "" {
		query = query.Where("source_branch_id = ? OR dest_branch_id = ?", branchID, branchID)
	}
	query.Count(&total)
	err := repository.ApplyPagination(query, params).Find(&movements).Error
	return movements, total, err
}
