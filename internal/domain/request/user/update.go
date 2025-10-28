package user

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type UpdateUserRequest struct {
	ID       uint   `json:"id" validate:"required"`
	Name     string `form:"name" json:"name" validate:"required"`
	Email    string `form:"email" json:"email" validate:"required"`
	Password string `form:"password" json:"password" validate:"required"`
}

func (r *UpdateUserRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
