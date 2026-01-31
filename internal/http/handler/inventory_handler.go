package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

type InventoryHandler struct {
	service inventory.Service
}

func NewInventoryHandler(service inventory.Service) *InventoryHandler {
	return &InventoryHandler{service: service}
}

func (h *InventoryHandler) RegisterRoutes(app *fiber.App, auth *fiberauth.Middleware) {
	group := app.Group("/api/v1/inventory", auth.Protected())

	// Categories
	group.Post("/categories", auth.RequireRole("admin", "manager"), h.CreateCategory)
	group.Get("/categories", h.ListCategories)

	// Items
	group.Post("/items", auth.RequireRole("admin", "manager"), h.CreateItem)
	group.Get("/items", h.ListItems)
	group.Get("/items/:id", h.GetItem)

	// Stock & Movements
	group.Post("/move", auth.RequireRole("admin", "manager", "staff"), h.RecordMovement)
	group.Get("/stock/:branchId", h.ListBranchStock)
}

func (h *InventoryHandler) CreateCategory(c *fiber.Ctx) error {
	var input inventory.CreateCategoryInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.CreateCategory(c.Context(), input)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Category created", res))
}

func (h *InventoryHandler) ListCategories(c *fiber.Ctx) error {
	res, err := h.service.ListCategories(c.Context())
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Categories retrieved", res))
}

func (h *InventoryHandler) CreateItem(c *fiber.Ctx) error {
	var input inventory.CreateItemInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.CreateItem(c.Context(), input)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Item created", res))
}

func (h *InventoryHandler) ListItems(c *fiber.Ctx) error {
	filter := inventory.ItemFilter{}
	if catID := c.Query("category_id"); catID != "" { filter.CategoryID = &catID }
	if search := c.Query("search"); search != "" { filter.Search = &search }
	
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	items, total, err := h.service.ListItems(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Items retrieved", items, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *InventoryHandler) GetItem(c *fiber.Ctx) error {
	res, err := h.service.GetItem(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Item retrieved", res))
}

func (h *InventoryHandler) RecordMovement(c *fiber.Ctx) error {
	var input inventory.RecordMovementInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	
	userID, _ := fiberauth.GetUserID(c)
	if err := h.service.RecordMovement(c.Context(), input, userID); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Stock movement recorded", nil))
}

func (h *InventoryHandler) ListBranchStock(c *fiber.Ctx) error {
	branchID := c.Params("branchId")
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	stocks, total, err := h.service.ListBranchStock(c.Context(), branchID, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Stock retrieved", stocks, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}
