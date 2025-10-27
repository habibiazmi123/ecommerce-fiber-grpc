package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	categoryRes "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
	categoryResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
)

type categoryService struct {
	mapper     mapper.CategoryMapping
	repository repository.CategoryRepository
	minio      minio.MyMinio
}

func NewCategoryService(repository repository.CategoryRepository, mapper mapper.CategoryMapping, minioClient minio.MyMinio) *categoryService {
	return &categoryService{
		repository: repository,
		mapper:     mapper,
		minio:      minioClient,
	}
}

func (s *categoryService) GetCategories() ([]*categoryRes.CategoryResponse, error) {
	res, err := s.repository.FindAll()
	if err != nil {
		return nil, err
	}

	responses := s.mapper.ToCategoriesResponse(res)

	return responses, nil
}

func (s *categoryService) CreateCategory(request *category.CreateCategoryRequest) (*categoryRes.CategoryResponse, error) {
	res, err := s.repository.Create(request)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToCategoryResponse(res)

	return response, nil
}

func (s *categoryService) GetCategory(id uint) (*categoryRes.CategoryResponse, error) {
	res, err := s.repository.FindById(id)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToCategoryResponse(res)

	return response, nil
}

func (s *categoryService) GetCategoryBySlug(slug string) (*categoryResponse.CategoryResponse, error) {
	res, err := s.repository.FindBySlug(slug)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToCategoryResponse(res)

	return response, nil
}

func (s *categoryService) UpdateCategory(request *category.UpdateCategoryRequest) (*categoryRes.CategoryResponse, error) {
	currentCategory, err := s.repository.FindById(request.ID)
	if err != nil {
		return nil, err
	}

	updateReq := category.UpdateCategoryRequest{
		ID:       request.ID,
		Name:     request.Name,
		FilePath: request.FilePath,
	}

	res, err := s.repository.Update(&updateReq)
	if err != nil {
		return nil, err
	}

	if request.FilePath != "" && currentCategory.ImageCategory != "" {
		s.minio.DeleteFile(currentCategory.ImageCategory)
	}

	response := s.mapper.ToCategoryResponse(res)

	return response, nil
}

func (s *categoryService) DeleteCategory(id uint) (*categoryRes.CategoryResponse, error) {
	res, err := s.repository.Delete(id)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToCategoryResponse(res)

	return response, nil
}
