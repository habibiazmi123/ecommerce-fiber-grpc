package service

import (
	midtransRequest "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/midtrans"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/midtrans"
	"github.com/midtrans/midtrans-go/snap"
)

type midtransService struct {
	snapClient *midtrans.SnapClient
}

func NewMidtransService(snapClient *midtrans.SnapClient) *midtransService {
	return &midtransService{snapClient: snapClient}
}

func (s *midtransService) CreateTransaction(request *midtransRequest.CreateMidtransRequest) (*snap.Response, error) {
	res, err := s.snapClient.CreateTransaction(*request)
	if err != nil {
		return nil, err
	}

	return res, nil
}
