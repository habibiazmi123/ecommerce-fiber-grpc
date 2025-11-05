package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/midtrans"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/order"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/product"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/review"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	categoryResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/category"
	orderResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/order"
	productResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/product"
	reviewResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/review"
	userResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"github.com/midtrans/midtrans-go/snap"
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

type ProductService interface {
	GetProducts() ([]*productResponse.ProductResponse, error)
	CreateProduct(request *product.CreateProductRequest) (*productResponse.ProductResponse, error)
	GetProduct(productID uint) (*productResponse.ProductResponse, error)
	GetProductSlug(slug string) (*productResponse.ProductResponse, error)
	UpdateProduct(request *product.UpdateProductRequest) (*productResponse.ProductResponse, error)
	DeleteProduct(productID uint) (*productResponse.ProductResponse, error)
}

type ReviewService interface {
	GetReviews() ([]*reviewResponse.ReviewResponse, error)
	GetReview(id uint) (*reviewResponse.ReviewResponse, error)
	CreateReview(request *review.CreateReviewRequest) (*reviewResponse.ReviewResponse, error)
}

type OrderService interface {
	GetAll() (*[]orderResponse.OrderResponses, error)
	GetByID(orderID int) (*orderResponse.OrderResponse, error)
	CreateOrder(request *order.CreateOrderRequest) (*models.Order, error)
	OrdersByUser(userID int) (*[]models.Order, error)
}

type MidtransService interface {
	CreateTransaction(request *midtrans.CreateMidtransRequest) (*snap.Response, error)
}
