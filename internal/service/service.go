package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
)

type Service struct {
	Category CategoryService
}

type Deps struct {
	Repository *repository.Repositories
	Mapper     mapper.Mapper
	Minio      minio.MyMinio
}

func NewService(deps Deps) *Service {
	return &Service{
		Category: NewCategoryService(
			deps.Repository.Category,
			deps.Mapper.CategoryMapper,
			deps.Minio,
		),
	}
}
