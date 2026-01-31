package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/schedule"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

type ScheduleHandler struct {
	service schedule.Service
}

func NewScheduleHandler(service schedule.Service) *ScheduleHandler {
	return &ScheduleHandler{service: service}
}

func (h *ScheduleHandler) RegisterRoutes(app *fiber.App, auth *fiberauth.Middleware) {
	group := app.Group("/api/v1/schedules", auth.Protected())

	// Shifts
	group.Post("/shifts", auth.RequireRole("admin", "manager"), h.CreateShift)
	group.Get("/shifts", h.ListShifts)
	group.Get("/shifts/:id", h.GetShift)
	group.Put("/shifts/:id", auth.RequireRole("admin", "manager"), h.UpdateShift)
	group.Delete("/shifts/:id", auth.RequireRole("admin"), h.DeleteShift)

	// Distribution Schedules
	group.Post("/distributions", auth.RequireRole("admin", "manager"), h.CreateDistributionSchedule)
	group.Get("/distributions", h.ListDistributionSchedules)
	group.Get("/distributions/:id", h.GetDistributionSchedule)
	group.Patch("/distributions/:id/status", auth.RequireRole("admin", "manager"), h.UpdateDistributionStatus)
}

func (h *ScheduleHandler) CreateShift(c *fiber.Ctx) error {
	var input schedule.CreateShiftInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.CreateShift(c.Context(), input)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Shift created", res))
}

func (h *ScheduleHandler) ListShifts(c *fiber.Ctx) error {
	filter := schedule.ShiftFilter{}
	if empID := c.Query("employee_id"); empID != "" { filter.EmployeeID = &empID }
	if branchID := c.Query("branch_id"); branchID != "" { filter.BranchID = &branchID }
	
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	shifts, total, err := h.service.ListShifts(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Shifts retrieved", shifts, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *ScheduleHandler) GetShift(c *fiber.Ctx) error {
	res, err := h.service.GetShift(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Shift retrieved", res))
}

func (h *ScheduleHandler) UpdateShift(c *fiber.Ctx) error {
	var input schedule.UpdateShiftInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.UpdateShift(c.Context(), c.Params("id"), input)
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Shift updated", res))
}

func (h *ScheduleHandler) DeleteShift(c *fiber.Ctx) error {
	if err := h.service.DeleteShift(c.Context(), c.Params("id")); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Shift deleted", nil))
}

func (h *ScheduleHandler) CreateDistributionSchedule(c *fiber.Ctx) error {
	var input schedule.CreateDistributionScheduleInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	
	userID, _ := fiberauth.GetUserID(c)
	res, err := h.service.CreateDistributionSchedule(c.Context(), input, userID)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Distribution schedule created", res))
}

func (h *ScheduleHandler) ListDistributionSchedules(c *fiber.Ctx) error {
	filter := schedule.DistributionScheduleFilter{}
	if schoolID := c.Query("school_id"); schoolID != "" { filter.SchoolID = &schoolID }
	if branchID := c.Query("branch_id"); branchID != "" { filter.BranchID = &branchID }

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	schedules, total, err := h.service.ListDistributionSchedules(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Schedules retrieved", schedules, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *ScheduleHandler) GetDistributionSchedule(c *fiber.Ctx) error {
	res, err := h.service.GetDistributionSchedule(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Schedule retrieved", res))
}

func (h *ScheduleHandler) UpdateDistributionStatus(c *fiber.Ctx) error {
	var input struct { Status schedule.ScheduleStatus `json:"status" validate:"required"` }
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	
	if err := h.service.UpdateDistributionStatus(c.Context(), c.Params("id"), input.Status); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Schedule status updated", nil))
}
