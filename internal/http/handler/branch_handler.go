package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/branch"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

// BranchHandler handles HTTP requests for branch operations
type BranchHandler struct {
	branchService branch.Service
}

// NewBranchHandler creates a new branch HTTP handler
func NewBranchHandler(branchService branch.Service) *BranchHandler {
	return &BranchHandler{
		branchService: branchService,
	}
}

// RegisterRoutes registers all branch routes
func (h *BranchHandler) RegisterRoutes(app *fiber.App, authMiddleware *fiberauth.Middleware) {
	branches := app.Group("/api/v1/branches", authMiddleware.Protected())

	// Branch CRUD
	branches.Get("", h.ListBranches)
	branches.Get("/:id", h.GetBranch)
	branches.Post("", authMiddleware.RequireRole("admin", "manager"), h.CreateBranch)
	branches.Put("/:id", authMiddleware.RequireRole("admin", "manager"), h.UpdateBranch)
	branches.Delete("/:id", authMiddleware.RequireRole("admin"), h.DeleteBranch)

	// Hierarchy operations
	branches.Get("/hierarchy/tree", h.GetHierarchy)
	branches.Get("/:id/children", h.GetChildren)
	branches.Get("/:id/descendants", h.GetDescendants)
	branches.Get("/:id/path", h.GetBranchPath)
	branches.Post("/:id/move", authMiddleware.RequireRole("admin"), h.MoveBranch)

	// Manager operations
	branches.Get("/manager/:managerId", h.GetBranchesByManager)
}

// CreateBranch creates a new branch
func (h *BranchHandler) CreateBranch(c *fiber.Ctx) error {
	var input branch.CreateBranchInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	branchData, err := h.branchService.CreateBranch(c.Context(), input)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse(
		"Branch created successfully",
		branchData,
	))
}

// GetBranch retrieves a branch by ID
func (h *BranchHandler) GetBranch(c *fiber.Ctx) error {
	id := c.Params("id")

	branchData, err := h.branchService.GetBranch(c.Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Branch retrieved successfully", branchData))
}

// UpdateBranch updates a branch
func (h *BranchHandler) UpdateBranch(c *fiber.Ctx) error {
	id := c.Params("id")

	var input branch.UpdateBranchInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	branchData, err := h.branchService.UpdateBranch(c.Context(), id, input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Branch updated successfully", branchData))
}

// DeleteBranch deletes a branch
func (h *BranchHandler) DeleteBranch(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.branchService.DeleteBranch(c.Context(), id); err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Branch deleted successfully", nil))
}

// ListBranches lists branches with filters
func (h *BranchHandler) ListBranches(c *fiber.Ctx) error {
	filter := branch.BranchFilter{}

	if parentID := c.Query("parent_branch_id"); parentID != "" {
		filter.ParentBranchID = &parentID
	}
	if managerID := c.Query("manager_id"); managerID != "" {
		filter.ManagerID = &managerID
	}
	if levelStr := c.Query("level"); levelStr != "" {
		if level := c.QueryInt("level", -1); level >= 0 {
			filter.Level = &level
		}
	}
	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true"
		filter.IsActive = &isActive
	}
	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 10)

	branches, total, err := h.branchService.ListBranches(c.Context(), filter, page, pageSize)
	if err != nil {
		return handleError(c, err)
	}

	pagination := common.PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: common.CalculateTotalPages(total, pageSize),
	}

	return c.JSON(common.PaginatedSuccessResponse(
		"Branches retrieved successfully",
		branches,
		pagination,
	))
}

// GetHierarchy gets the complete branch hierarchy
func (h *BranchHandler) GetHierarchy(c *fiber.Ctx) error {
	hierarchy, err := h.branchService.GetHierarchy(c.Context())
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Hierarchy retrieved successfully", hierarchy))
}

// GetChildren gets direct children of a branch
func (h *BranchHandler) GetChildren(c *fiber.Ctx) error {
	id := c.Params("id")

	children, err := h.branchService.GetChildren(c.Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Children retrieved successfully", children))
}

// GetDescendants gets all descendants of a branch
func (h *BranchHandler) GetDescendants(c *fiber.Ctx) error {
	id := c.Params("id")

	descendants, err := h.branchService.GetDescendants(c.Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Descendants retrieved successfully", descendants))
}

// GetBranchPath gets the path from root to a branch
func (h *BranchHandler) GetBranchPath(c *fiber.Ctx) error {
	id := c.Params("id")

	path, err := h.branchService.GetBranchPath(c.Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Branch path retrieved successfully", path))
}

// MoveBranch moves a branch to a new parent
func (h *BranchHandler) MoveBranch(c *fiber.Ctx) error {
	id := c.Params("id")

	var input struct {
		NewParentID string `json:"new_parent_id"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	if err := h.branchService.MoveBranch(c.Context(), id, input.NewParentID); err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Branch moved successfully", nil))
}

// GetBranchesByManager gets branches managed by a user
func (h *BranchHandler) GetBranchesByManager(c *fiber.Ctx) error {
	managerID := c.Params("managerId")

	branches, err := h.branchService.GetBranchesByManager(c.Context(), managerID)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Branches retrieved successfully", branches))
}
