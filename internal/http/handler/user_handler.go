package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/domain/user"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	userService user.Service
}

// NewUserHandler creates a new user HTTP handler
func NewUserHandler(userService user.Service) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// RegisterRoutes registers all user routes
func (h *UserHandler) RegisterRoutes(app *fiber.App, authMiddleware *fiberauth.Middleware) {
	// Public routes
	auth := app.Group("/api/v1/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.RefreshToken)

	// Protected routes
	users := app.Group("/api/v1/users", authMiddleware.Protected())
	users.Post("/logout", h.Logout)
	users.Get("/me", h.GetCurrentUser)
	users.Put("/me", h.UpdateCurrentUser)
	users.Put("/me/password", h.ChangePassword)

	// Admin routes
	admin := users.Group("", authMiddleware.RequireRole("admin"))
	admin.Get("", h.ListUsers)
	admin.Get("/:id", h.GetUser)
	admin.Post("", h.CreateUser)
	admin.Put("/:id", h.UpdateUser)
	admin.Delete("/:id", h.DeleteUser)
}

// Register godoc
// @Summary Register a new user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body user.RegisterInput true "Registration data"
// @Success 201 {object} common.Response
// @Failure 400 {object} common.Response
// @Failure 409 {object} common.Response
// @Router /api/v1/auth/register [post]
func (h *UserHandler) Register(c *fiber.Ctx) error {
	var input user.RegisterInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	usr, err := h.userService.Register(c.Context(), input)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse(
		"User registered successfully",
		usr,
	))
}

// Login godoc
// @Summary Login user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body user.LoginInput true "Login credentials"
// @Success 200 {object} common.Response
// @Failure 401 {object} common.Response
// @Router /api/v1/auth/login [post]
func (h *UserHandler) Login(c *fiber.Ctx) error {
	var input user.LoginInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	tokens, usr, err := h.userService.Login(c.Context(), input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse(
		"Login successful",
		fiber.Map{
			"tokens": tokens,
			"user":   usr,
		},
	))
}

// RefreshToken godoc
// @Summary Refresh access token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body map[string]string true "Refresh token"
// @Success 200 {object} common.Response
// @Failure 401 {object} common.Response
// @Router /api/v1/auth/refresh [post]
func (h *UserHandler) RefreshToken(c *fiber.Ctx) error {
	var input struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	tokens, err := h.userService.RefreshToken(c.Context(), input.RefreshToken)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse(
		"Token refreshed successfully",
		tokens,
	))
}

// Logout godoc
// @Summary Logout user
// @Tags Authentication
// @Security BearerAuth
// @Produce json
// @Success 200 {object} common.Response
// @Router /api/v1/users/logout [post]
func (h *UserHandler) Logout(c *fiber.Ctx) error {
	userID, err := fiberauth.GetUserID(c)
	if err != nil {
		return handleError(c, err)
	}

	if err := h.userService.Logout(c.Context(), userID); err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Logout successful", nil))
}

// GetCurrentUser godoc
// @Summary Get current user profile
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} common.Response
// @Router /api/v1/users/me [get]
func (h *UserHandler) GetCurrentUser(c *fiber.Ctx) error {
	userID, err := fiberauth.GetUserID(c)
	if err != nil {
		return handleError(c, err)
	}

	usr, err := h.userService.GetUserByID(c.Context(), userID)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("User retrieved successfully", usr))
}

// UpdateCurrentUser godoc
// @Summary Update current user profile
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body user.UpdateUserInput true "Update data"
// @Success 200 {object} common.Response
// @Router /api/v1/users/me [put]
func (h *UserHandler) UpdateCurrentUser(c *fiber.Ctx) error {
	userID, err := fiberauth.GetUserID(c)
	if err != nil {
		return handleError(c, err)
	}

	var input user.UpdateUserInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	// Users cannot change their own role
	input.Role = nil

	usr, err := h.userService.UpdateUser(c.Context(), userID, input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("User updated successfully", usr))
}

// ChangePassword godoc
// @Summary Change user password
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Password change data"
// @Success 200 {object} common.Response
// @Router /api/v1/users/me/password [put]
func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	userID, err := fiberauth.GetUserID(c)
	if err != nil {
		return handleError(c, err)
	}

	var input struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	if err := h.userService.ChangePassword(c.Context(), userID, input.OldPassword, input.NewPassword); err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("Password changed successfully", nil))
}

// GetUser godoc
// @Summary Get user by ID (Admin only)
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} common.Response
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id := c.Params("id")

	usr, err := h.userService.GetUserByID(c.Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("User retrieved successfully", usr))
}

// CreateUser godoc
// @Summary Create new user (Admin only)
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body user.CreateUserInput true "User data"
// @Success 201 {object} common.Response
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var input user.CreateUserInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	usr, err := h.userService.CreateUser(c.Context(), input)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(common.SuccessResponse(
		"User created successfully",
		usr,
	))
}

// UpdateUser godoc
// @Summary Update user (Admin only)
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body user.UpdateUserInput true "Update data"
// @Success 200 {object} common.Response
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")

	var input user.UpdateUserInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(
			common.ValidationError("Invalid request body", "body"),
		))
	}

	usr, err := h.userService.UpdateUser(c.Context(), id, input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("User updated successfully", usr))
}

// DeleteUser godoc
// @Summary Delete user (Admin only)
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} common.Response
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.userService.DeleteUser(c.Context(), id); err != nil {
		return handleError(c, err)
	}

	return c.JSON(common.SuccessResponse("User deleted successfully", nil))
}

// ListUsers godoc
// @Summary List users with filters (Admin only)
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Param role query string false "Filter by role"
// @Param branch_id query string false "Filter by branch"
// @Param is_active query boolean false "Filter by active status"
// @Param search query string false "Search in username/email"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} common.PaginatedResponse
// @Router /api/v1/users [get]
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	filter := user.UserFilter{}

	if role := c.Query("role"); role != "" {
		filter.Role = &role
	}
	if branchID := c.Query("branch_id"); branchID != "" {
		filter.BranchID = &branchID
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

	users, total, err := h.userService.ListUsers(c.Context(), filter, page, pageSize)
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
		"Users retrieved successfully",
		users,
		pagination,
	))
}

// handleError converts domain errors to HTTP responses
func handleError(c *fiber.Ctx, err error) error {
	if appErr, ok := err.(*common.AppError); ok {
		switch appErr.Err {
		case common.ErrNotFound:
			return c.Status(fiber.StatusNotFound).JSON(common.ErrorResponse(appErr))
		case common.ErrInvalidInput:
			return c.Status(fiber.StatusBadRequest).JSON(common.ErrorResponse(appErr))
		case common.ErrUnauthorized:
			return c.Status(fiber.StatusUnauthorized).JSON(common.ErrorResponse(appErr))
		case common.ErrForbidden:
			return c.Status(fiber.StatusForbidden).JSON(common.ErrorResponse(appErr))
		case common.ErrConflict:
			return c.Status(fiber.StatusConflict).JSON(common.ErrorResponse(appErr))
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(common.ErrorResponse(appErr))
		}
	}

	return c.Status(fiber.StatusInternalServerError).JSON(common.ErrorResponse(
		common.InternalError("Internal server error", err),
	))
}
