package gapi

import (
	"context"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/midtrans"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type midtransHandleGrpc struct {
	pb.UnimplementedMidtransServiceServer
	midtrans service.MidtransService
}

func NewMidtransHandleGrpc(midtrans service.MidtransService) *midtransHandleGrpc {
	return &midtransHandleGrpc{
		midtrans: midtrans,
	}
}

func (h *midtransHandleGrpc) CreateTransaction(ctx context.Context, req *pb.CreateMidtransRequest) (*pb.SnapResponse, error) {
	createRequest := midtrans.CreateMidtransRequest{
		GrossAmount: int(req.GrossAmount),
		Name:        req.Name,
		Email:       req.Email,
		Phone:       req.Phone,
	}

	if err := createRequest.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error")
	}

	res, err := h.midtrans.CreateTransaction(&createRequest)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.SnapResponse{
		Token:         res.Token,
		RedirectUrl:   res.RedirectURL,
		StatusCode:    res.StatusCode,
		ErrorMessages: res.ErrorMessages,
	}, nil
}
