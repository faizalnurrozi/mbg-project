package branch

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// repositoryImpl implements the Repository interface
type repositoryImpl struct {
	repository.BaseRepository
}

// NewRepository creates a new branch repository
func NewRepository(db *gorm.DB) Repository {
	return &repositoryImpl{
		BaseRepository: repository.NewBaseRepository(db),
	}
}

// Create creates a new branch
func (r *repositoryImpl) Create(ctx context.Context, branch *Branch) error {
	if err := r.WithContext(ctx).Create(branch).Error; err != nil {
		return fmt.Errorf("failed to create branch: %w", err)
	}
	return nil
}

// Update updates an existing branch
func (r *repositoryImpl) Update(ctx context.Context, branch *Branch) error {
	result := r.WithContext(ctx).Save(branch)
	if result.Error != nil {
		return fmt.Errorf("failed to update branch: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return common.ErrNotFound
	}
	return nil
}

// Delete deletes a branch by ID
func (r *repositoryImpl) Delete(ctx context.Context, id string) error {
	result := r.WithContext(ctx).Delete(&Branch{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete branch: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return common.ErrNotFound
	}
	return nil
}

// FindByID finds a branch by ID
func (r *repositoryImpl) FindByID(ctx context.Context, id string) (*Branch, error) {
	var branch Branch
	if err := r.WithContext(ctx).Where("id = ?", id).First(&branch).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find branch by ID: %w", err)
	}
	return &branch, nil
}

// FindByCode finds a branch by code
func (r *repositoryImpl) FindByCode(ctx context.Context, code string) (*Branch, error) {
	var branch Branch
	if err := r.WithContext(ctx).Where("code = ?", code).First(&branch).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find branch by code: %w", err)
	}
	return &branch, nil
}

// List returns a paginated list of branches with optional filters
func (r *repositoryImpl) List(ctx context.Context, filter BranchFilter, params repository.PaginationParams) ([]*Branch, int64, error) {
	var branches []*Branch
	var total int64

	// Build query with filters
	query := r.WithContext(ctx).Model(&Branch{})
	query = r.applyFilters(query, filter)

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count branches: %w", err)
	}

	// Apply pagination
	query = repository.ApplyPagination(query, params)

	// Execute query
	if err := query.Find(&branches).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list branches: %w", err)
	}

	return branches, total, nil
}

// applyFilters applies filters to the query
func (r *repositoryImpl) applyFilters(query *gorm.DB, filter BranchFilter) *gorm.DB {
	if filter.ParentBranchID != nil {
		if *filter.ParentBranchID == "" {
			// Root branches (no parent)
			query = query.Where("parent_branch_id IS NULL")
		} else {
			query = query.Where("parent_branch_id = ?", *filter.ParentBranchID)
		}
	}
	if filter.ManagerID != nil {
		query = query.Where("manager_id = ?", *filter.ManagerID)
	}
	if filter.Level != nil {
		query = query.Where("level = ?", *filter.Level)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + *filter.Search + "%"
		query = query.Where("code LIKE ? OR name LIKE ? OR address LIKE ?", searchPattern, searchPattern, searchPattern)
	}
	return query
}

// ExistsByCode checks if a branch with the given code exists
func (r *repositoryImpl) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	if err := r.WithContext(ctx).Model(&Branch{}).Where("code = ?", code).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check code existence: %w", err)
	}
	return count > 0, nil
}

// FindChildren finds all direct children of a branch
func (r *repositoryImpl) FindChildren(ctx context.Context, parentID string) ([]*Branch, error) {
	var branches []*Branch
	if err := r.WithContext(ctx).
		Where("parent_branch_id = ?", parentID).
		Order("name ASC").
		Find(&branches).Error; err != nil {
		return nil, fmt.Errorf("failed to find children: %w", err)
	}
	return branches, nil
}

// FindDescendants finds all descendants of a branch (recursive via SQL)
func (r *repositoryImpl) FindDescendants(ctx context.Context, parentID string) ([]*Branch, error) {
	var branches []*Branch
	
	// Use recursive CTE to find all descendants
	query := `
		WITH RECURSIVE branch_tree AS (
			SELECT * FROM branches WHERE parent_branch_id = ?
			UNION ALL
			SELECT b.* FROM branches b
			INNER JOIN branch_tree bt ON b.parent_branch_id = bt.id
		)
		SELECT * FROM branch_tree ORDER BY level, name
	`
	
	if err := r.WithContext(ctx).Raw(query, parentID).Scan(&branches).Error; err != nil {
		return nil, fmt.Errorf("failed to find descendants: %w", err)
	}
	
	return branches, nil
}

// FindByParent finds branches by parent ID
func (r *repositoryImpl) FindByParent(ctx context.Context, parentID *string) ([]*Branch, error) {
	var branches []*Branch
	query := r.WithContext(ctx)
	
	if parentID == nil {
		query = query.Where("parent_branch_id IS NULL")
	} else {
		query = query.Where("parent_branch_id = ?", *parentID)
	}
	
	if err := query.Order("name ASC").Find(&branches).Error; err != nil {
		return nil, fmt.Errorf("failed to find branches by parent: %w", err)
	}
	
	return branches, nil
}

// FindByManager finds branches managed by a specific user
func (r *repositoryImpl) FindByManager(ctx context.Context, managerID string) ([]*Branch, error) {
	var branches []*Branch
	if err := r.WithContext(ctx).
		Where("manager_id = ?", managerID).
		Order("name ASC").
		Find(&branches).Error; err != nil {
		return nil, fmt.Errorf("failed to find branches by manager: %w", err)
	}
	return branches, nil
}

// GetHierarchy gets the complete branch hierarchy
func (r *repositoryImpl) GetHierarchy(ctx context.Context) (*BranchHierarchy, error) {
	var allBranches []*Branch
	if err := r.WithContext(ctx).Order("level ASC, name ASC").Find(&allBranches).Error; err != nil {
		return nil, fmt.Errorf("failed to get branches: %w", err)
	}

	// Build hierarchy map
	branchMap := make(map[string]*BranchWithChildren)
	for _, b := range allBranches {
		branchMap[b.ID] = &BranchWithChildren{
			Branch:   b,
			Children: []*BranchWithChildren{},
		}
	}

	// Build tree structure
	var roots []*BranchWithChildren
	maxLevel := 0

	for _, b := range allBranches {
		if b.Level > maxLevel {
			maxLevel = b.Level
		}

		node := branchMap[b.ID]
		if b.ParentBranchID == nil {
			// Root node
			roots = append(roots, node)
		} else {
			// Add to parent's children
			if parent, ok := branchMap[*b.ParentBranchID]; ok {
				parent.Children = append(parent.Children, node)
			}
		}
	}

	return &BranchHierarchy{
		TotalBranches: len(allBranches),
		MaxLevel:      maxLevel,
		Root:          roots,
	}, nil
}

// GetBranchPath gets the path from root to a specific branch
func (r *repositoryImpl) GetBranchPath(ctx context.Context, branchID string) ([]*Branch, error) {
	var path []*Branch
	
	// Use recursive CTE to get path to root
	query := `
		WITH RECURSIVE branch_path AS (
			SELECT * FROM branches WHERE id = ?
			UNION ALL
			SELECT b.* FROM branches b
			INNER JOIN branch_path bp ON b.id = bp.parent_branch_id
		)
		SELECT * FROM branch_path ORDER BY level ASC
	`
	
	if err := r.WithContext(ctx).Raw(query, branchID).Scan(&path).Error; err != nil {
		return nil, fmt.Errorf("failed to get branch path: %w", err)
	}
	
	return path, nil
}

// UpdateLevel updates the level of a branch
func (r *repositoryImpl) UpdateLevel(ctx context.Context, branchID string, level int) error {
	result := r.WithContext(ctx).Model(&Branch{}).Where("id = ?", branchID).Update("level", level)
	if result.Error != nil {
		return fmt.Errorf("failed to update level: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return common.ErrNotFound
	}
	return nil
}

// CountChildren counts direct children of a branch
func (r *repositoryImpl) CountChildren(ctx context.Context, parentID string) (int, error) {
	var count int64
	if err := r.WithContext(ctx).Model(&Branch{}).Where("parent_branch_id = ?", parentID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count children: %w", err)
	}
	return int(count), nil
}
