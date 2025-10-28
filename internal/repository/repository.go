package repository

import "gorm.io/gorm"

type Repositories struct {
	Category CategoryRepository
	User     UserRepository
}

func NewRepository(db *gorm.DB) *Repositories {
	return &Repositories{
		Category: NewCategoryRepository(db),
		User:     NewUserRepository(db),
	}
}
