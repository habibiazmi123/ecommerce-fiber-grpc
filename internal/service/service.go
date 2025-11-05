package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/hashing"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/midtrans"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
)

type Service struct {
	Category CategoryService
	Auth     AuthService
	User     UserService
	Product  ProductService
	Review   ReviewService
	Order    OrderService
	Midtrans MidtransService
}

type Deps struct {
	Repository *repository.Repositories
	Mapper     mapper.Mapper
	Minio      minio.MyMinio
	Hashing    hashing.Hashing
	Token      auth.TokenManager
	Snap       *midtrans.SnapClient
}

func NewService(deps Deps) *Service {
	return &Service{
		Category: NewCategoryService(
			deps.Repository.Category,
			deps.Mapper.CategoryMapper,
			deps.Minio,
		),
		Auth: NewAuthService(
			deps.Repository.User,
			deps.Hashing,
			deps.Mapper.UserMapper,
			deps.Token,
		),
		User: NewUserService(
			deps.Repository.User,
			deps.Mapper.UserMapper,
		),
		Product: NewProductService(
			deps.Repository.Product,
			deps.Mapper.ProductMapper,
		),
		Review: NewReviewService(
			deps.Repository.Review,
			deps.Mapper.ReviewMapper,
		),
		Order: NewOrderService(
			deps.Repository.Order,
			deps.Mapper.OrderMapper,
		),
		Midtrans: NewMidtransService(
			deps.Snap,
		),
	}
}
