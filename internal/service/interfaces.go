package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	categoryResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
)

type CategoryService interface {
	GetCategories() ([]*categoryResponse.CategoryResponse, error)
	CreateCategory(request *category.CreateCategoryRequest) (*categoryResponse.CategoryResponse, error)
	GetCategory(id uint) (*categoryResponse.CategoryResponse, error)
	GetCategoryBySlug(slug string) (*categoryResponse.CategoryResponse, error)
	UpdateCategory(request *category.UpdateCategoryRequest) (*categoryResponse.CategoryResponse, error)
	DeleteCategory(id uint) (*categoryResponse.CategoryResponse, error)
}
