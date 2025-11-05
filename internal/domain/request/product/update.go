package product

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type UpdateProductRequest struct {
	ID           uint   `json:"id" validate:"required"`
	Name         string `json:"name"`
	CategoryID   int    `json:"category_id"`
	Description  string `json:"description"`
	Price        int    `json:"price"`
	Brand        string `json:"brand"`
	CountInStock int    `json:"count_in_stock"`
	Weight       int    `json:"weight"`
	Rating       int    `json:"rating,omitempty"`
	FilePath     string `json:"file"`
}

func (r *UpdateProductRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
