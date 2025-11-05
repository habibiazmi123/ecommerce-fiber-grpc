package repository

import "gorm.io/gorm"

type Repositories struct {
	Category CategoryRepository
	User     UserRepository
	Product  ProductRepository
	Review   ReviewRepository
	Order    OrderRepository
}

func NewRepository(db *gorm.DB) *Repositories {
	return &Repositories{
		Category: NewCategoryRepository(db),
		User:     NewUserRepository(db),
		Product:  NewProductRepository(db),
		Review:   NewReviewRepository(db),
		Order:    NewOrderRepository(db),
	}
}
