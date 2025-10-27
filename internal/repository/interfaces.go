package repository

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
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
