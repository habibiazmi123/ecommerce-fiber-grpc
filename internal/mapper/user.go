package mapper

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
)

type userMapper struct {
}

func NewUserMapper() *userMapper {
	return &userMapper{}
}

func (m *userMapper) ToUserResponse(request *models.User) *user.UserResponse {
	response := &user.UserResponse{
		ID:        request.ID,
		Name:      request.Name,
		Email:     request.Email,
		IsStaff:   request.IsStaff,
		CreatedAt: request.CreatedAt.String(),
		UpdatedAt: request.UpdatedAt.String(),
	}

	return response
}

func (m *userMapper) ToUsersResponse(requests *[]models.User) []*user.UserResponse {
	var responses []*user.UserResponse
	for _, request := range *requests {
		responses = append(responses, m.ToUserResponse(&request))
	}
	return responses
}
