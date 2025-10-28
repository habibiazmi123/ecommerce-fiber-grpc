package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	categoryResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
	userResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/user"
)

type AuthService interface {
	Register(input *auth.RegisterRequest) (*userResponse.UserResponse, error)
	Login(input *auth.LoginRequest) (*response.Token, error)
	RefreshToken(input auth.RefreshTokenRequest) (*response.Token, error)
}

type UserService interface {
	GetUsers() ([]*userResponse.UserResponse, error)
	CreateUser(request *auth.RegisterRequest) (*userResponse.UserResponse, error)
	GetUser(id uint) (*userResponse.UserResponse, error)
	UpdateUser(request *user.UpdateUserRequest) (*userResponse.UserResponse, error)
	DeleteUser(id uint) (*userResponse.UserResponse, error)
}

type CategoryService interface {
	GetCategories() ([]*categoryResponse.CategoryResponse, error)
	CreateCategory(request *category.CreateCategoryRequest) (*categoryResponse.CategoryResponse, error)
	GetCategory(id uint) (*categoryResponse.CategoryResponse, error)
	GetCategoryBySlug(slug string) (*categoryResponse.CategoryResponse, error)
	UpdateCategory(request *category.UpdateCategoryRequest) (*categoryResponse.CategoryResponse, error)
	DeleteCategory(id uint) (*categoryResponse.CategoryResponse, error)
}
