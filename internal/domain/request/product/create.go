package product

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type CreateProductRequest struct {
	Name         string `json:"name" validate:"required"`
	CategoryID   int    `json:"category_id" validate:"required"`
	Description  string `json:"description"`
	Price        int    `json:"price" validate:"required"`
	Brand        string `json:"brand" validate:"required"`
	CountInStock int    `json:"count_in_stock" validate:"required"`
	Weight       int    `json:"weight" validate:"required"`
	Rating       int    `json:"rating,omitempty"`
	FilePath     string `json:"image_product" validate:"required"`
}

func (r *CreateProductRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
