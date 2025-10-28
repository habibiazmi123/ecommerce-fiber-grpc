package gapi

import (
	"context"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type userHandleGrpc struct {
	pb.UnimplementedUserServiceServer
	user service.UserService
}

func NewUserHandleGrpc(user service.UserService) *userHandleGrpc {
	return &userHandleGrpc{
		user: user,
	}
}

func (h *userHandleGrpc) GetUsers(ctx context.Context, req *pb.GetUsersRequest) (*pb.UsersResponse, error) {
	res, err := h.user.GetUsers()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	var users []*pb.User

	for _, user := range res {
		users = append(users, &pb.User{
			Id:        int64(user.ID),
			Name:      user.Name,
			Email:     user.Email,
			IsStaff:   user.IsStaff,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		})
	}

	return &pb.UsersResponse{
		Users: users,
	}, nil
}

func (h *userHandleGrpc) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.UserResponse, error) {
	newUser := auth.RegisterRequest{
		Name:            req.Name,
		Email:           req.Email,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	}

	if err := newUser.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error: %s", err)
	}

	res, err := h.user.CreateUser(&newUser)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.UserResponse{
		User: &pb.User{
			Id:        int64(res.ID),
			Name:      res.Name,
			Email:     res.Email,
			IsStaff:   res.IsStaff,
			CreatedAt: res.CreatedAt,
			UpdatedAt: res.UpdatedAt,
		},
	}, nil
}

func (h *userHandleGrpc) GetUser(ctx context.Context, req *pb.UserRequest) (*pb.UserResponse, error) {
	res, err := h.user.GetUser(uint(req.GetId()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.UserResponse{
		User: &pb.User{
			Id:        int64(res.ID),
			Name:      res.Name,
			Email:     res.Email,
			IsStaff:   res.IsStaff,
			CreatedAt: res.CreatedAt,
			UpdatedAt: res.UpdatedAt,
		},
	}, nil
}

func (h *userHandleGrpc) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	reqUser := user.UpdateUserRequest{
		ID:       uint(req.Id),
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	if err := reqUser.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error: %s", err)
	}

	res, err := h.user.UpdateUser(&reqUser)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.UserResponse{
		User: &pb.User{
			Id:        int64(res.ID),
			Name:      res.Name,
			Email:     res.Email,
			IsStaff:   res.IsStaff,
			CreatedAt: res.CreatedAt,
			UpdatedAt: res.UpdatedAt,
		},
	}, nil
}

func (h *userHandleGrpc) DeleteUser(ctx context.Context, req *pb.UserRequest) (*pb.DeleteUserResponse, error) {
	_, err := h.user.DeleteUser(uint(req.GetId()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.DeleteUserResponse{
		Success: true,
	}, nil
}
