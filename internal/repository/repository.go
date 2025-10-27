package repository

import "gorm.io/gorm"

type Repositories struct {
	Category CategoryRepository
}

func NewRepository(db *gorm.DB) *Repositories {
	return &Repositories{
		Category: NewCategoryRepository(db),
	}
}
