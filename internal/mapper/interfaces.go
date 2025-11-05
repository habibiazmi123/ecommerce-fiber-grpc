package mapper

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/order"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/product"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/review"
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

type ProductMapping interface {
	ToProductResponse(request *models.Product) *product.ProductResponse
	ToProductsResponse(request *[]models.Product) []*product.ProductResponse
}

type ReviewMapping interface {
	ToReviewResponse(request *models.Review) *review.ReviewResponse
	ToReviewsResponse(request *[]models.Review) []*review.ReviewResponse
}

type OrderMapping interface {
	ToOrderResponse(requests *models.Order) *order.OrderResponse
	ToOrderResponses(request *[]models.Order) []order.OrderResponses
}
