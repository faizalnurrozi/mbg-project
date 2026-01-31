package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/distribution"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

type DistributionHandler struct {
	service distribution.Service
}

func NewDistributionHandler(service distribution.Service) *DistributionHandler {
	return &DistributionHandler{service: service}
}

func (h *DistributionHandler) RegisterRoutes(app *fiber.App, auth *fiberauth.Middleware) {
	group := app.Group("/api/v1/distribution", auth.Protected())

	// Schools
	group.Post("/schools", auth.RequireRole("admin", "manager"), h.CreateSchool)
	group.Get("/schools", h.ListSchools)
	group.Get("/schools/:id", h.GetSchool)
	group.Put("/schools/:id", auth.RequireRole("admin", "manager"), h.UpdateSchool)

	// Distribution Orders
	group.Post("/orders", auth.RequireRole("admin", "manager"), h.CreateDistributionOrder)
	group.Get("/orders", h.ListDistributionOrders)
	group.Get("/orders/:id", h.GetDistributionOrder)
	group.Put("/orders/:id/ship", auth.RequireRole("admin", "manager", "staff"), h.ShipDistributionOrder)
	group.Put("/orders/:id/deliver", auth.RequireRole("admin", "manager", "staff"), h.DeliverDistributionOrder)
	group.Put("/orders/:id/cancel", auth.RequireRole("admin", "manager"), h.CancelDistributionOrder)
}

func (h *DistributionHandler) CreateSchool(c *fiber.Ctx) error {
	var input distribution.CreateSchoolInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.CreateSchool(c.Context(), input)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("School created", res))
}

func (h *DistributionHandler) ListSchools(c *fiber.Ctx) error {
	filter := distribution.SchoolFilter{}
	if search := c.Query("search"); search != "" { filter.Search = &search }
	
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	schools, total, err := h.service.ListSchools(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Schools retrieved", schools, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *DistributionHandler) GetSchool(c *fiber.Ctx) error {
	res, err := h.service.GetSchool(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("School retrieved", res))
}

func (h *DistributionHandler) UpdateSchool(c *fiber.Ctx) error {
	var input distribution.CreateSchoolInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.UpdateSchool(c.Context(), c.Params("id"), input)
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("School updated", res))
}

func (h *DistributionHandler) CreateDistributionOrder(c *fiber.Ctx) error {
	var input distribution.CreateDistributionOrderInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	
	userID, _ := fiberauth.GetUserID(c)
	res, err := h.service.CreateDistributionOrder(c.Context(), input, userID)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Distribution order created", res))
}

func (h *DistributionHandler) ListDistributionOrders(c *fiber.Ctx) error {
	filter := distribution.DistributionFilter{}
	if schoolID := c.Query("school_id"); schoolID != "" { filter.SchoolID = &schoolID }
	if branchID := c.Query("branch_id"); branchID != "" { filter.BranchID = &branchID }
	if status := c.Query("status"); status != "" { 
		s := distribution.DistributionStatus(status)
		filter.Status = &s 
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	orders, total, err := h.service.ListDistributionOrders(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Orders retrieved", orders, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *DistributionHandler) GetDistributionOrder(c *fiber.Ctx) error {
	res, err := h.service.GetDistributionOrder(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Distribution order retrieved", res))
}

func (h *DistributionHandler) ShipDistributionOrder(c *fiber.Ctx) error {
	userID, _ := fiberauth.GetUserID(c)
	if err := h.service.ShipDistributionOrder(c.Context(), c.Params("id"), userID); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Order shipped and stock deducted", nil))
}

func (h *DistributionHandler) DeliverDistributionOrder(c *fiber.Ctx) error {
	userID, _ := fiberauth.GetUserID(c)
	if err := h.service.DeliverDistributionOrder(c.Context(), c.Params("id"), userID); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Order delivered", nil))
}

func (h *DistributionHandler) CancelDistributionOrder(c *fiber.Ctx) error {
	userID, _ := fiberauth.GetUserID(c)
	if err := h.service.CancelDistributionOrder(c.Context(), c.Params("id"), userID); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Order cancelled", nil))
}
