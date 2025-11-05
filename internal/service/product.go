package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/product"
	productResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/product"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
)

type productService struct {
	repository repository.ProductRepository
	mapper     mapper.ProductMapping
}

func NewProductService(repository repository.ProductRepository, mapper mapper.ProductMapping) *productService {
	return &productService{
		repository: repository,
		mapper:     mapper,
	}
}

func (s *productService) GetProducts() ([]*productResponse.ProductResponse, error) {
	res, err := s.repository.FindAll()
	if err != nil {
		return nil, err
	}

	responses := s.mapper.ToProductsResponse(res)

	return responses, nil
}

func (s *productService) CreateProduct(request *product.CreateProductRequest) (*productResponse.ProductResponse, error) {
	res, err := s.repository.Create(request)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToProductResponse(res)

	return response, err
}

func (s *productService) GetProduct(productID uint) (*productResponse.ProductResponse, error) {
	res, err := s.repository.FindById(productID)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToProductResponse(res)

	return response, err
}

func (s *productService) GetProductSlug(slug string) (*productResponse.ProductResponse, error) {
	res, err := s.repository.FindBySlug(slug)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToProductResponse(res)

	return response, err
}

func (s *productService) UpdateProduct(request *product.UpdateProductRequest) (*productResponse.ProductResponse, error) {
	res, err := s.repository.Update(request)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToProductResponse(res)

	return response, err
}

func (s *productService) DeleteProduct(productID uint) (*productResponse.ProductResponse, error) {
	res, err := s.repository.Delete(productID)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToProductResponse(res)

	return response, err
}
