package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/order"
	orderResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/order"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
)

type orderService struct {
	repository repository.OrderRepository
	mapper     mapper.OrderMapping
}

func NewOrderService(repository repository.OrderRepository, mapper mapper.OrderMapping) *orderService {
	return &orderService{
		repository: repository,
		mapper:     mapper,
	}
}

func (s *orderService) GetAll() (*[]orderResponse.OrderResponses, error) {
	res, err := s.repository.FindAll()
	if err != nil {
		return nil, err
	}

	mapper := s.mapper.ToOrderResponses(res)

	return &mapper, nil
}

func (s *orderService) GetByID(orderID int) (*orderResponse.OrderResponse, error) {
	res, err := s.repository.FindById(uint(orderID))
	if err != nil {
		return nil, err
	}

	mapper := s.mapper.ToOrderResponse(res)

	return mapper, nil
}

func (s *orderService) CreateOrder(request *order.CreateOrderRequest) (*models.Order, error) {
	res, err := s.repository.Create(request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (s *orderService) OrdersByUser(userID int) (*[]models.Order, error) {
	res, err := s.repository.FindByUser(uint(userID))
	if err != nil {
		return nil, err
	}

	return res, nil
}
