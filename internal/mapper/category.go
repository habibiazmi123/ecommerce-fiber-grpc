package mapper

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
)

type categoryMapper struct {
	minio *minio.MyMinio
}

func NewCategoryMapper(minioClient *minio.MyMinio) *categoryMapper {
	return &categoryMapper{
		minio: minioClient,
	}
}

func (m *categoryMapper) ToCategoryResponse(request *models.Category) *category.CategoryResponse {
	response := &category.CategoryResponse{
		ID:          request.ID,
		Name:        request.Name,
		Description: request.Description,
		Slug:        request.SlugCategory,
		CreatedAt:   request.CreatedAt.String(),
		UpdatedAt:   request.UpdatedAt.String(),
	}

	if request.ImageCategory != "" {
		response.ImageURL = m.minio.GetPublicURL(request.ImageCategory)
	}

	return response
}

func (m *categoryMapper) ToCategoriesResponse(requests *[]models.Category) []*category.CategoryResponse {
	var responses []*category.CategoryResponse
	for _, request := range *requests {
		responses = append(responses, m.ToCategoryResponse(&request))
	}
	return responses
}
