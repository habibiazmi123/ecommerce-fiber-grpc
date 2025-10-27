package category

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type CreateCategoryRequest struct {
	Name     string `form:"name" json:"name" validate:"required"`
	FilePath string `form:"file" json:"file" validate:"required"`
}

func (r *CreateCategoryRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
