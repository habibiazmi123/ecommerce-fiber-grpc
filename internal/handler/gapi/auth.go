package gapi

import (
	"context"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type authHandlerGrpc struct {
	pb.UnimplementedAuthServiceServer
	auth service.AuthService
}

func NewAuthHandlerGrpc(auth service.AuthService) *authHandlerGrpc {
	return &authHandlerGrpc{
		auth: auth,
	}
}

func (a *authHandlerGrpc) RegisterUser(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	user := auth.RegisterRequest{
		Name:            req.Name,
		Email:           req.Email,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	}

	if err := user.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error: %s", err)
	}

	res, err := a.auth.Register(&user)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err)
	}

	return &pb.RegisterResponse{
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

func (a *authHandlerGrpc) LoginUser(ctx context.Context, req *pb.LoginRequest) (*pb.AuthResponse, error) {
	user := auth.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	}

	if err := user.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error: %s", err)
	}

	res, err := a.auth.Login(&user)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.AuthResponse{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
	}, nil
}

func (a *authHandlerGrpc) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.AuthResponse, error) {
	token := auth.RefreshTokenRequest{
		RefreshToken: req.RefreshToken,
	}

	res, err := a.auth.RefreshToken(token)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.AuthResponse{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
	}, nil
}
