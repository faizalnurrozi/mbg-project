package user

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/proto/user"
)

type grpcHandler struct {
	user.UnimplementedUserServiceServer
	service Service
}

func NewGRPCHandler(service Service) user.UserServiceServer {
	return &grpcHandler{
		service: service,
	}
}

func (h *grpcHandler) Register(ctx context.Context, req *user.RegisterRequest) (*user.RegisterResponse, error) {
	input := RegisterInput{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	}
	if req.BranchId != "" {
		input.BranchID = &req.BranchId
	}

	u, err := h.service.Register(ctx, input)
	if err != nil {
		return nil, err
	}

	return &user.RegisterResponse{
		User:    toProtoUser(u),
		Message: "User registered successfully",
	}, nil
}

func (h *grpcHandler) Login(ctx context.Context, req *user.LoginRequest) (*user.LoginResponse, error) {
	input := LoginInput{
		Username: req.Username,
		Password: req.Password,
	}

	tokens, u, err := h.service.Login(ctx, input)
	if err != nil {
		return nil, err
	}

	return &user.LoginResponse{
		Tokens:  toProtoTokenPair(tokens),
		User:    toProtoUser(u),
		Message: "Login successful",
	}, nil
}

func (h *grpcHandler) RefreshToken(ctx context.Context, req *user.RefreshTokenRequest) (*user.RefreshTokenResponse, error) {
	tokens, err := h.service.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return &user.RefreshTokenResponse{
		Tokens:  toProtoTokenPair(tokens),
		Message: "Token refreshed successfully",
	}, nil
}

func (h *grpcHandler) Logout(ctx context.Context, req *user.LogoutRequest) (*user.LogoutResponse, error) {
	err := h.service.Logout(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	return &user.LogoutResponse{
		Message: "Logged out successfully",
	}, nil
}

func (h *grpcHandler) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.GetUserResponse, error) {
	u, err := h.service.GetUserByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &user.GetUserResponse{
		User: toProtoUser(u),
	}, nil
}

func (h *grpcHandler) CreateUser(ctx context.Context, req *user.CreateUserRequest) (*user.CreateUserResponse, error) {
	input := CreateUserInput{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	}
	if req.BranchId != "" {
		input.BranchID = &req.BranchId
	}

	u, err := h.service.CreateUser(ctx, input)
	if err != nil {
		return nil, err
	}

	return &user.CreateUserResponse{
		User:    toProtoUser(u),
		Message: "User created successfully",
	}, nil
}

func (h *grpcHandler) UpdateUser(ctx context.Context, req *user.UpdateUserRequest) (*user.UpdateUserResponse, error) {
	input := UpdateUserInput{
		Username: &req.Username,
		Email:    &req.Email,
		Role:     &req.Role,
		IsActive: &req.IsActive,
	}
	if req.BranchId != "" {
		input.BranchID = &req.BranchId
	}

	u, err := h.service.UpdateUser(ctx, req.Id, input)
	if err != nil {
		return nil, err
	}

	return &user.UpdateUserResponse{
		User:    toProtoUser(u),
		Message: "User updated successfully",
	}, nil
}

func (h *grpcHandler) DeleteUser(ctx context.Context, req *user.DeleteUserRequest) (*user.DeleteUserResponse, error) {
	err := h.service.DeleteUser(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &user.DeleteUserResponse{
		Message: "User deleted successfully",
	}, nil
}

func (h *grpcHandler) ListUsers(ctx context.Context, req *user.ListUsersRequest) (*user.ListUsersResponse, error) {
	filter := UserFilter{}
	if req.Role != "" {
		filter.Role = &req.Role
	}
	if req.BranchId != "" {
		filter.BranchID = &req.BranchId
	}
	if req.Search != "" {
		filter.Search = &req.Search
	}
	filter.IsActive = &req.IsActive

	users, total, err := h.service.ListUsers(ctx, filter, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}

	protoUsers := make([]*user.User, len(users))
	for i, u := range users {
		protoUsers[i] = toProtoUser(u)
	}

	return &user.ListUsersResponse{
		Users:    protoUsers,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (h *grpcHandler) ChangePassword(ctx context.Context, req *user.ChangePasswordRequest) (*user.ChangePasswordResponse, error) {
	err := h.service.ChangePassword(ctx, req.UserId, req.OldPassword, req.NewPassword)
	if err != nil {
		return nil, err
	}

	return &user.ChangePasswordResponse{
		Message: "Password changed successfully",
	}, nil
}

// Helper functions for mapping
func toProtoUser(u *User) *user.User {
	if u == nil {
		return nil
	}
	branchID := ""
	if u.BranchID != nil {
		branchID = *u.BranchID
	}
	return &user.User{
		Id:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		Role:      u.Role,
		BranchId:  branchID,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: u.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func toProtoTokenPair(tp *TokenPair) *user.TokenPair {
	if tp == nil {
		return nil
	}
	return &user.TokenPair{
		AccessToken:  tp.AccessToken,
		RefreshToken: tp.RefreshToken,
		ExpiresIn:    tp.ExpiresIn,
	}
}
