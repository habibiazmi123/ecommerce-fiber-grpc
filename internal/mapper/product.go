package mapper

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/product"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
)

type productMapper struct {
}

func NewProductMapper() *productMapper {
	return &productMapper{}
}

func (m *productMapper) ToProductResponse(request *models.Product) *product.ProductResponse {
	response := &product.ProductResponse{
		ID:           int(request.ID),
		Name:         request.Name,
		Description:  request.Description,
		Slug:         request.SlugProduct,
		Brand:        request.Brand,
		Weight:       request.Weight,
		Rating:       int(request.Rating),
		ImagePath:    request.ImageProduct,
		Price:        request.Price,
		CountInStock: request.CountInStock,
		CategoryID:   int(request.CategoryID),
		CreatedAt:    request.CreatedAt.String(),
		UpdatedAt:    request.UpdatedAt.String(),
	}

	return response
}

func (m *productMapper) ToProductsResponse(requests *[]models.Product) []*product.ProductResponse {
	var responses []*product.ProductResponse
	for _, request := range *requests {
		responses = append(responses, m.ToProductResponse(&request))
	}
	return responses
}
