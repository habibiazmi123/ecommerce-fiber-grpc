package repository

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/order"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/product"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/review"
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

type ProductRepository interface {
	FindAll() (*[]models.Product, error)
	FindBySlug(slug string) (*models.Product, error)
	FindById(id uint) (*models.Product, error)
	Create(request *product.CreateProductRequest) (*models.Product, error)
	UpdateQuantity(id uint, quantity int) (bool, error)
	Update(request *product.UpdateProductRequest) (*models.Product, error)
	Delete(id uint) (*models.Product, error)
	CountProduct() (int, error)
}

type ReviewRepository interface {
	FindAll() (*[]models.Review, error)
	FindById(id uint) (*models.Review, error)
	Create(request *review.CreateReviewRequest) (*models.Review, error)
}

type OrderRepository interface {
	FindAll() (*[]models.Order, error)
	Create(request *order.CreateOrderRequest) (*models.Order, error)
	FindByUser(userID uint) (*[]models.Order, error)
	FindById(orderId uint) (*models.Order, error)
	CountOrder() (int, error)
	CalculateYearlyRevenue() ([]int, error)
	SumTotalPrice() (int, error)
}
