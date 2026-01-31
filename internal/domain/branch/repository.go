package branch

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for branch data access
type Repository interface {
	repository.BaseRepository

	// Create creates a new branch
	Create(ctx context.Context, branch *Branch) error

	// Update updates an existing branch
	Update(ctx context.Context, branch *Branch) error

	// Delete deletes a branch by ID (soft delete recommended)
	Delete(ctx context.Context, id string) error

	// FindByID finds a branch by ID
	FindByID(ctx context.Context, id string) (*Branch, error)

	// FindByCode finds a branch by code
	FindByCode(ctx context.Context, code string) (*Branch, error)

	// List returns a paginated list of branches with optional filters
	List(ctx context.Context, filter BranchFilter, params repository.PaginationParams) ([]*Branch, int64, error)

	// ExistsByCode checks if a branch with the given code exists
	ExistsByCode(ctx context.Context, code string) (bool, error)

	// FindChildren finds all direct children of a branch
	FindChildren(ctx context.Context, parentID string) ([]*Branch, error)

	// FindDescendants finds all descendants of a branch (recursive)
	FindDescendants(ctx context.Context, parentID string) ([]*Branch, error)

	// FindByParent finds branches by parent ID
	FindByParent(ctx context.Context, parentID *string) ([]*Branch, error)

	// FindByManager finds branches managed by a specific user
	FindByManager(ctx context.Context, managerID string) ([]*Branch, error)

	// GetHierarchy gets the complete branch hierarchy
	GetHierarchy(ctx context.Context) (*BranchHierarchy, error)

	// GetBranchPath gets the path from root to a specific branch
	GetBranchPath(ctx context.Context, branchID string) ([]*Branch, error)

	// UpdateLevel updates the level of a branch (used when moving in hierarchy)
	UpdateLevel(ctx context.Context, branchID string, level int) error

	// CountChildren counts direct children of a branch
	CountChildren(ctx context.Context, parentID string) (int, error)
}
