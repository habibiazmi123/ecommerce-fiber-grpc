package mapper

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
)

type CategoryMapping interface {
	ToCategoryResponse(request *models.Category) *category.CategoryResponse
	ToCategoriesResponse(request *[]models.Category) []*category.CategoryResponse
}

type UserMapping interface {
	ToUserResponse(request *models.User) *user.UserResponse
	ToUsersResponse(request *[]models.User) []*user.UserResponse
}
