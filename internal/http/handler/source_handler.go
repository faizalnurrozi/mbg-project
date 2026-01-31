package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/source"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

type SourceHandler struct {
	service source.Service
}

func NewSourceHandler(service source.Service) *SourceHandler {
	return &SourceHandler{service: service}
}

func (h *SourceHandler) RegisterRoutes(app *fiber.App, auth *fiberauth.Middleware) {
	group := app.Group("/api/v1/source", auth.Protected())

	// Suppliers
	group.Post("/suppliers", auth.RequireRole("admin", "manager"), h.CreateSupplier)
	group.Get("/suppliers", h.ListSuppliers)
	group.Get("/suppliers/:id", h.GetSupplier)
	group.Put("/suppliers/:id", auth.RequireRole("admin", "manager"), h.UpdateSupplier)

	// Procurement Orders
	group.Post("/procurements", auth.RequireRole("admin", "manager"), h.CreateProcurementOrder)
	group.Get("/procurements", h.ListProcurementOrders)
	group.Get("/procurements/:id", h.GetProcurementOrder)
	group.Put("/procurements/:id/receive", auth.RequireRole("admin", "manager"), h.ReceiveProcurementOrder)
	group.Put("/procurements/:id/cancel", auth.RequireRole("admin", "manager"), h.CancelProcurementOrder)
}

func (h *SourceHandler) CreateSupplier(c *fiber.Ctx) error {
	var input source.CreateSupplierInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.CreateSupplier(c.Context(), input)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Supplier created", res))
}

func (h *SourceHandler) ListSuppliers(c *fiber.Ctx) error {
	filter := source.SupplierFilter{}
	if search := c.Query("search"); search != "" { filter.Search = &search }
	
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	suppliers, total, err := h.service.ListSuppliers(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Suppliers retrieved", suppliers, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *SourceHandler) GetSupplier(c *fiber.Ctx) error {
	res, err := h.service.GetSupplier(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Supplier retrieved", res))
}

func (h *SourceHandler) UpdateSupplier(c *fiber.Ctx) error {
	var input source.CreateSupplierInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.UpdateSupplier(c.Context(), c.Params("id"), input)
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Supplier updated", res))
}

func (h *SourceHandler) CreateProcurementOrder(c *fiber.Ctx) error {
	var input source.CreateProcurementOrderInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	
	userID, _ := fiberauth.GetUserID(c)
	res, err := h.service.CreateProcurementOrder(c.Context(), input, userID)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Procurement order created", res))
}

func (h *SourceHandler) ListProcurementOrders(c *fiber.Ctx) error {
	filter := source.ProcurementFilter{}
	if supplierID := c.Query("supplier_id"); supplierID != "" { filter.SupplierID = &supplierID }
	if branchID := c.Query("branch_id"); branchID != "" { filter.BranchID = &branchID }
	if status := c.Query("status"); status != "" { 
		s := source.ProcurementStatus(status)
		filter.Status = &s 
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	orders, total, err := h.service.ListProcurementOrders(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Orders retrieved", orders, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *SourceHandler) GetProcurementOrder(c *fiber.Ctx) error {
	res, err := h.service.GetProcurementOrder(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Procurement order retrieved", res))
}

func (h *SourceHandler) ReceiveProcurementOrder(c *fiber.Ctx) error {
	userID, _ := fiberauth.GetUserID(c)
	if err := h.service.ReceiveProcurementOrder(c.Context(), c.Params("id"), userID); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Order received and stock updated", nil))
}

func (h *SourceHandler) CancelProcurementOrder(c *fiber.Ctx) error {
	userID, _ := fiberauth.GetUserID(c)
	if err := h.service.CancelProcurementOrder(c.Context(), c.Params("id"), userID); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Order cancelled", nil))
}
