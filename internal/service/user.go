package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/user"
	userResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
)

type userService struct {
	mapper     mapper.UserMapping
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository, mapper mapper.UserMapping) *userService {
	return &userService{
		repository: repository,
		mapper:     mapper,
	}
}

func (s *userService) GetUsers() ([]*userResponse.UserResponse, error) {
	res, err := s.repository.FindAll()
	if err != nil {
		return nil, err
	}

	responses := s.mapper.ToUsersResponse(res)

	return responses, nil
}

func (s *userService) CreateUser(request *auth.RegisterRequest) (*userResponse.UserResponse, error) {
	res, err := s.repository.Create(request)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToUserResponse(res)

	return response, nil
}

func (s *userService) GetUser(id uint) (*userResponse.UserResponse, error) {
	res, err := s.repository.FindById(id)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToUserResponse(res)

	return response, nil
}

func (s *userService) UpdateUser(request *user.UpdateUserRequest) (*userResponse.UserResponse, error) {
	res, err := s.repository.FindById(request.ID)
	if err != nil {
		return nil, err
	}

	updateReq := user.UpdateUserRequest{
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password,
	}

	res, err = s.repository.Update(&updateReq)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToUserResponse(res)

	return response, nil
}

func (s *userService) DeleteUser(id uint) (*userResponse.UserResponse, error) {
	res, err := s.repository.Delete(id)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToUserResponse(res)

	return response, nil
}
