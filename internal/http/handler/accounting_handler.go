package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

type AccountingHandler struct {
	service accounting.Service
}

func NewAccountingHandler(service accounting.Service) *AccountingHandler {
	return &AccountingHandler{service: service}
}

func (h *AccountingHandler) RegisterRoutes(app *fiber.App, auth *fiberauth.Middleware) {
	group := app.Group("/api/v1/accounting", auth.Protected())

	// Accounts
	group.Post("/accounts", auth.RequireRole("admin", "manager"), h.CreateAccount)
	group.Get("/accounts", h.ListAccounts)
	group.Get("/accounts/:id", h.GetAccount)

	// Journal Entries
	group.Post("/journal-entries", auth.RequireRole("admin", "manager"), h.CreateJournalEntry)
	group.Get("/journal-entries", h.ListJournalEntries)
	group.Get("/journal-entries/:id", h.GetJournalEntry)
	group.Put("/journal-entries/:id/post", auth.RequireRole("admin", "manager"), h.PostJournalEntry)

	// Reports
	group.Get("/reports/balance-sheet", h.GetBalanceSheet)
}

func (h *AccountingHandler) CreateAccount(c *fiber.Ctx) error {
	var input accounting.CreateAccountInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	res, err := h.service.CreateAccount(c.Context(), input)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Account created", res))
}

func (h *AccountingHandler) ListAccounts(c *fiber.Ctx) error {
	filter := accounting.AccountFilter{}
	if accType := c.Query("type"); accType != "" {
		t := accounting.AccountType(accType)
		filter.Type = &t
	}
	if search := c.Query("search"); search != "" { filter.Search = &search }
	
	res, err := h.service.ListAccounts(c.Context(), filter)
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Accounts retrieved", res))
}

func (h *AccountingHandler) GetAccount(c *fiber.Ctx) error {
	res, err := h.service.GetAccount(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Account retrieved", res))
}

func (h *AccountingHandler) CreateJournalEntry(c *fiber.Ctx) error {
	var input accounting.CreateJournalEntryInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid body", "body")))
	}
	
	userID, _ := fiberauth.GetUserID(c)
	res, err := h.service.CreateJournalEntry(c.Context(), input, userID)
	if err != nil { return handleError(c, err) }
	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse("Journal entry created", res))
}

func (h *AccountingHandler) ListJournalEntries(c *fiber.Ctx) error {
	filter := accounting.JournalFilter{}
	if status := c.Query("status"); status != "" {
		s := accounting.JournalStatus(status)
		filter.Status = &s
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	entries, total, err := h.service.ListJournalEntries(c.Context(), filter, page, pageSize)
	if err != nil { return handleError(c, err) }

	return c.JSON(common.PaginatedSuccessResponse("Journal entries retrieved", entries, common.PaginationMeta{
		Page: page, PageSize: pageSize, TotalItems: total, TotalPages: common.CalculateTotalPages(total, pageSize),
	}))
}

func (h *AccountingHandler) GetJournalEntry(c *fiber.Ctx) error {
	res, err := h.service.GetJournalEntry(c.Context(), c.Params("id"))
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Journal entry retrieved", res))
}

func (h *AccountingHandler) PostJournalEntry(c *fiber.Ctx) error {
	if err := h.service.PostJournalEntry(c.Context(), c.Params("id")); err != nil {
		return handleError(c, err)
	}
	return c.JSON(common.SuccessResponse("Journal entry posted to ledger", nil))
}

func (h *AccountingHandler) GetBalanceSheet(c *fiber.Ctx) error {
	dateStr := c.Query("date")
	date := time.Now()
	if dateStr != "" {
		var err error
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(common.ValidationError("Invalid date format", "date")))
		}
	}

	res, err := h.service.GetBalanceSheet(c.Context(), date)
	if err != nil { return handleError(c, err) }
	return c.JSON(common.SuccessResponse("Balance sheet retrieved", res))
}
