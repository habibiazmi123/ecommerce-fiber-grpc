package mapper

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"

type Mapper struct {
	CategoryMapper CategoryMapping
	UserMapper     UserMapping
	ProductMapper  ProductMapping
	ReviewMapper   ReviewMapping
	OrderMapper    OrderMapping
}

type Deps struct {
	Minio *minio.MyMinio
}

func NewMapper(deps Deps) *Mapper {
	return &Mapper{
		CategoryMapper: NewCategoryMapper(deps.Minio),
		UserMapper:     NewUserMapper(),
		ProductMapper:  NewProductMapper(),
		ReviewMapper:   NewReviewMapper(),
		OrderMapper:    NewOrderMapper(),
	}
}
