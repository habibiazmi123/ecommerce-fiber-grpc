package category

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type UpdateCategoryRequest struct {
	ID       uint   `json:"id" validate:"required"`
	Name     string `json:"name" validate:"required"`
	FilePath string `json:"file_path"`
}

func (r *UpdateCategoryRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
