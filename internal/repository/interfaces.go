package repository

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
)

type CategoryRepository interface {
	FindAll() (*[]models.Category, error)
	Create(request *category.CreateCategoryRequest) (*models.Category, error)
	FindById(id uint) (*models.Category, error)
	FindBySlug(slug string) (*models.Category, error)
	Update(request *category.UpdateCategoryRequest) (*models.Category, error)
	Delete(id uint) (*models.Category, error)
}

type UserRepository interface {
	FindAll() (*[]models.User, error)
	Create(request *auth.RegisterRequest) (*models.User, error)
	FindById(id uint) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	Update(updateUser *user.UpdateUserRequest) (*models.User, error)
	Delete(id uint) (*models.User, error)
	CountUser() (int, error)
}
