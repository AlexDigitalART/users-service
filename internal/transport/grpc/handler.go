package grpc

import (
	"context"

	userpb "github.com/AlexDigitalART/project-protos/proto/users"
	"github.com/AlexDigitalART/users-service/internal/user"
)

type Handler struct {
	svc *user.Service
	userpb.UnimplementedUserServiceServer
}

func NewHandler(svc *user.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	newUser := user.User{
		Email: req.GetEmail(),
	}

	err := h.svc.CreateUser(&newUser)
	if err != nil {
		return nil, err
	}

	return &userpb.CreateUserResponse{
		User: &userpb.User{
			Id:    newUser.ID,
			Email: newUser.Email,
		},
	}, nil
}

func (h *Handler) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {

	foundUser, err := h.svc.GetUserByID(req.GetId())
	if err != nil {
		return nil, err
	}

	return &userpb.GetUserResponse{
		User: &userpb.User{
			Id:    foundUser.ID,
			Email: foundUser.Email,
		},
	}, nil
}

func (h *Handler) ListUsers(ctx context.Context, req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	users, err := h.svc.GetAllUsers()
	if err != nil {
		return nil, err
	}

	var pbUsers []*userpb.User
	for _, u := range users {
		pbUsers = append(pbUsers, &userpb.User{
			Id:    u.ID,
			Email: u.Email,
		})
	}

	return &userpb.ListUsersResponse{
		Users: pbUsers,
	}, nil
}

func (h *Handler) UpdateUser(ctx context.Context, req *userpb.UpdateUserRequest) (*userpb.UpdateUserResponse, error) {
	updateData := user.User{
		Email: req.GetEmail(),
	}

	err := h.svc.UpdateUserByID(req.GetId(), &updateData)
	if err != nil {
		return nil, err
	}

	return &userpb.UpdateUserResponse{
		User: &userpb.User{
			Id:    req.GetId(),
			Email: req.GetEmail(),
		},
	}, nil
}

func (h *Handler) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.DeleteUserResponse, error) {
	err := h.svc.DeleteUserByID(req.GetId())
	if err != nil {
		return nil, err
	}

	return &userpb.DeleteUserResponse{}, nil
}
