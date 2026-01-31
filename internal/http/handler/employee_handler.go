package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/employee"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

type EmployeeHandler struct {
	service employee.Service
}

func NewEmployeeHandler(service employee.Service) *EmployeeHandler {
	return &EmployeeHandler{service: service}
}

func (h *EmployeeHandler) RegisterRoutes(app *fiber.App, auth *fiberauth.Middleware) {
	group := app.Group("/api/v1/employees", auth.Protected())

	group.Post("/", auth.RequireRole("admin", "manager"), h.CreateEmployee)
	group.Get("/", h.ListEmployees)
	group.Get("/:id", h.GetEmployee)
	group.Put("/:id", auth.RequireRole("admin", "manager"), h.UpdateEmployee)
	group.Delete("/:id", auth.RequireRole("admin"), h.DeleteEmployee)
}

func (h *EmployeeHandler) CreateEmployee(c *fiber.Ctx) error {
	var input employee.CreateEmployeeInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.CreateEmployee(c.Context(), input)
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Employee created", res))
}

func (h *EmployeeHandler) ListEmployees(c *fiber.Ctx) error {
	filter := employee.EmployeeFilter{}
	if branchID := c.Query("branch_id"); branchID != "" {
		filter.BranchID = &branchID
	}
	if position := c.Query("position"); position != "" {
		filter.Position = &position
	}
	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	emps, total, err := h.service.ListEmployees(c.Context(), filter, page, pageSize)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.PaginatedSuccessResponse("Employees retrieved", emps, common.PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *EmployeeHandler) GetEmployee(c *fiber.Ctx) error {
	res, err := h.service.GetEmployee(c.Context(), c.Params("id"))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Employee retrieved", res))
}

func (h *EmployeeHandler) UpdateEmployee(c *fiber.Ctx) error {
	var input employee.UpdateEmployeeInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.UpdateEmployee(c.Context(), c.Params("id"), input)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Employee updated", res))
}

func (h *EmployeeHandler) DeleteEmployee(c *fiber.Ctx) error {
	if err := h.service.DeleteEmployee(c.Context(), c.Params("id")); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Employee deleted", nil))
}
