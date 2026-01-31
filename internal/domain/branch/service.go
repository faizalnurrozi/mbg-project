package branch

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Service defines the branch service interface
type Service interface {
	// CreateBranch creates a new branch
	CreateBranch(ctx context.Context, input CreateBranchInput) (*Branch, error)

	// GetBranch retrieves a branch by ID
	GetBranch(ctx context.Context, id string) (*Branch, error)

	// GetBranchByCode retrieves a branch by code
	GetBranchByCode(ctx context.Context, code string) (*Branch, error)

	// UpdateBranch updates a branch
	UpdateBranch(ctx context.Context, id string, input UpdateBranchInput) (*Branch, error)

	// DeleteBranch deletes a branch
	DeleteBranch(ctx context.Context, id string) error

	// ListBranches returns a paginated list of branches
	ListBranches(ctx context.Context, filter BranchFilter, page, pageSize int) ([]*Branch, int64, error)

	// GetChildren gets direct children of a branch
	GetChildren(ctx context.Context, branchID string) ([]*Branch, error)

	// GetDescendants gets all descendants of a branch
	GetDescendants(ctx context.Context, branchID string) ([]*Branch, error)

	// GetHierarchy gets the complete branch hierarchy
	GetHierarchy(ctx context.Context) (*BranchHierarchy, error)

	// GetBranchPath gets the path from root to a branch
	GetBranchPath(ctx context.Context, branchID string) ([]*Branch, error)

	// MoveBranch moves a branch to a new parent
	MoveBranch(ctx context.Context, branchID, newParentID string) error

	// GetBranchesByManager gets branches managed by a user
	GetBranchesByManager(ctx context.Context, managerID string) ([]*Branch, error)
}

// serviceImpl implements the Service interface
type serviceImpl struct {
	repo   Repository
	cache  *cache.Cache
	logger logger.Logger
}

// NewService creates a new branch service
func NewService(repo Repository, cache *cache.Cache, logger logger.Logger) Service {
	return &serviceImpl{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

// CreateBranch creates a new branch
func (s *serviceImpl) CreateBranch(ctx context.Context, input CreateBranchInput) (*Branch, error) {
	// Check if code already exists
	exists, err := s.repo.ExistsByCode(ctx, input.Code)
	if err != nil {
		return nil, common.InternalError("failed to check code", err)
	}
	if exists {
		return nil, common.ConflictError("branch code already exists")
	}

	// Determine level based on parent
	level := 0
	if input.ParentBranchID != nil {
		parent, err := s.repo.FindByID(ctx, *input.ParentBranchID)
		if err != nil {
			if err == common.ErrNotFound {
				return nil, common.ValidationError("parent branch not found", "parent_branch_id")
			}
			return nil, common.InternalError("failed to find parent branch", err)
		}
		level = parent.Level + 1
	}

	// Create branch
	branch := &Branch{
		ID:             uuid.New().String(),
		Code:           input.Code,
		Name:           input.Name,
		Address:        input.Address,
		Phone:          input.Phone,
		ParentBranchID: input.ParentBranchID,
		ManagerID:      input.ManagerID,
		Level:          level,
		IsActive:       true,
	}

	if err := s.repo.Create(ctx, branch); err != nil {
		return nil, common.InternalError("failed to create branch", err)
	}

	// Invalidate hierarchy cache
	_ = s.cache.Delete(ctx, "branches:hierarchy")

	s.logger.Info(ctx, "branch created", "branch_id", branch.ID, "code", branch.Code)
	return branch, nil
}

// GetBranch retrieves a branch by ID
func (s *serviceImpl) GetBranch(ctx context.Context, id string) (*Branch, error) {
	// Try cache first
	cacheKey := fmt.Sprintf("branch:%s", id)
	var branch Branch
	if err := s.cache.Get(ctx, cacheKey, &branch); err == nil {
		return &branch, nil
	}

	// Fetch from database
	branchPtr, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("branch", id)
		}
		return nil, common.InternalError("failed to get branch", err)
	}

	// Cache the result
	_ = s.cache.SetWithTTL(ctx, cacheKey, branchPtr, cache.DefaultCacheTTL)

	return branchPtr, nil
}

// GetBranchByCode retrieves a branch by code
func (s *serviceImpl) GetBranchByCode(ctx context.Context, code string) (*Branch, error) {
	branch, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("branch", code)
		}
		return nil, common.InternalError("failed to get branch", err)
	}
	return branch, nil
}

// UpdateBranch updates a branch
func (s *serviceImpl) UpdateBranch(ctx context.Context, id string, input UpdateBranchInput) (*Branch, error) {
	// Get existing branch
	branch, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("branch", id)
		}
		return nil, common.InternalError("failed to find branch", err)
	}

	// Update fields
	if input.Name != nil {
		branch.Name = *input.Name
	}
	if input.Address != nil {
		branch.Address = *input.Address
	}
	if input.Phone != nil {
		branch.Phone = *input.Phone
	}
	if input.ManagerID != nil {
		branch.ManagerID = input.ManagerID
	}
	if input.IsActive != nil {
		branch.IsActive = *input.IsActive
	}

	// Save changes
	if err := s.repo.Update(ctx, branch); err != nil {
		return nil, common.InternalError("failed to update branch", err)
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("branch:%s", id)
	_ = s.cache.Delete(ctx, cacheKey)
	_ = s.cache.Delete(ctx, "branches:hierarchy")

	s.logger.Info(ctx, "branch updated", "branch_id", branch.ID)
	return branch, nil
}

// DeleteBranch deletes a branch
func (s *serviceImpl) DeleteBranch(ctx context.Context, id string) error {
	// Check if branch has children
	childCount, err := s.repo.CountChildren(ctx, id)
	if err != nil {
		return common.InternalError("failed to check children", err)
	}
	if childCount > 0 {
		return common.ValidationError("cannot delete branch with children", "id")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if err == common.ErrNotFound {
			return common.NotFoundError("branch", id)
		}
		return common.InternalError("failed to delete branch", err)
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("branch:%s", id)
	_ = s.cache.Delete(ctx, cacheKey)
	_ = s.cache.Delete(ctx, "branches:hierarchy")

	s.logger.Info(ctx, "branch deleted", "branch_id", id)
	return nil
}

// ListBranches returns a paginated list of branches
func (s *serviceImpl) ListBranches(ctx context.Context, filter BranchFilter, page, pageSize int) ([]*Branch, int64, error) {
	params := repository.PaginationParams{
		Page:     page,
		PageSize: pageSize,
		OrderBy:  "name",
		SortDesc: false,
	}

	branches, total, err := s.repo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, common.InternalError("failed to list branches", err)
	}

	return branches, total, nil
}

// GetChildren gets direct children of a branch
func (s *serviceImpl) GetChildren(ctx context.Context, branchID string) ([]*Branch, error) {
	children, err := s.repo.FindChildren(ctx, branchID)
	if err != nil {
		return nil, common.InternalError("failed to get children", err)
	}
	return children, nil
}

// GetDescendants gets all descendants of a branch
func (s *serviceImpl) GetDescendants(ctx context.Context, branchID string) ([]*Branch, error) {
	descendants, err := s.repo.FindDescendants(ctx, branchID)
	if err != nil {
		return nil, common.InternalError("failed to get descendants", err)
	}
	return descendants, nil
}

// GetHierarchy gets the complete branch hierarchy
func (s *serviceImpl) GetHierarchy(ctx context.Context) (*BranchHierarchy, error) {
	// Try cache first
	var hierarchy BranchHierarchy
	if err := s.cache.Get(ctx, "branches:hierarchy", &hierarchy); err == nil {
		return &hierarchy, nil
	}

	// Build hierarchy
	hierarchyPtr, err := s.repo.GetHierarchy(ctx)
	if err != nil {
		return nil, common.InternalError("failed to get hierarchy", err)
	}

	// Cache the result
	_ = s.cache.SetWithTTL(ctx, "branches:hierarchy", hierarchyPtr, cache.DefaultCacheTTL)

	return hierarchyPtr, nil
}

// GetBranchPath gets the path from root to a branch
func (s *serviceImpl) GetBranchPath(ctx context.Context, branchID string) ([]*Branch, error) {
	path, err := s.repo.GetBranchPath(ctx, branchID)
	if err != nil {
		return nil, common.InternalError("failed to get branch path", err)
	}
	return path, nil
}

// MoveBranch moves a branch to a new parent
func (s *serviceImpl) MoveBranch(ctx context.Context, branchID, newParentID string) error {
	// Get branch
	branch, err := s.repo.FindByID(ctx, branchID)
	if err != nil {
		if err == common.ErrNotFound {
			return common.NotFoundError("branch", branchID)
		}
		return common.InternalError("failed to find branch", err)
	}

	// Prevent circular reference
	if newParentID == branchID {
		return common.ValidationError("branch cannot be its own parent", "new_parent_id")
	}

	// Check if new parent exists
	newParent, err := s.repo.FindByID(ctx, newParentID)
	if err != nil {
		if err == common.ErrNotFound {
			return common.ValidationError("new parent branch not found", "new_parent_id")
		}
		return common.InternalError("failed to find new parent", err)
	}

	// Check if moving to a descendant (circular reference)
	descendants, err := s.repo.FindDescendants(ctx, branchID)
	if err != nil {
		return common.InternalError("failed to check descendants", err)
	}
	for _, desc := range descendants {
		if desc.ID == newParentID {
			return common.ValidationError("cannot move branch to its own descendant", "new_parent_id")
		}
	}

	// Update branch
	branch.ParentBranchID = &newParentID
	branch.Level = newParent.Level + 1

	if err := s.repo.Update(ctx, branch); err != nil {
		return common.InternalError("failed to move branch", err)
	}

	// Update levels of all descendants
	if err := s.updateDescendantLevels(ctx, branchID, branch.Level); err != nil {
		return common.InternalError("failed to update descendant levels", err)
	}

	// Invalidate cache
	_ = s.cache.Delete(ctx, fmt.Sprintf("branch:%s", branchID))
	_ = s.cache.Delete(ctx, "branches:hierarchy")

	s.logger.Info(ctx, "branch moved", "branch_id", branchID, "new_parent_id", newParentID)
	return nil
}

// updateDescendantLevels recursively updates levels of descendants
func (s *serviceImpl) updateDescendantLevels(ctx context.Context, parentID string, parentLevel int) error {
	children, err := s.repo.FindChildren(ctx, parentID)
	if err != nil {
		return err
	}

	for _, child := range children {
		newLevel := parentLevel + 1
		if err := s.repo.UpdateLevel(ctx, child.ID, newLevel); err != nil {
			return err
		}
		// Recursively update grandchildren
		if err := s.updateDescendantLevels(ctx, child.ID, newLevel); err != nil {
			return err
		}
	}

	return nil
}

// GetBranchesByManager gets branches managed by a user
func (s *serviceImpl) GetBranchesByManager(ctx context.Context, managerID string) ([]*Branch, error) {
	branches, err := s.repo.FindByManager(ctx, managerID)
	if err != nil {
		return nil, common.InternalError("failed to get branches by manager", err)
	}
	return branches, nil
}
