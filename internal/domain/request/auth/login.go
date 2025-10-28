package auth

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type LoginRequest struct {
	Email    string `form:"email" json:"email" validate:"required,email"`
	Password string `form:"password" json:"password" validate:"required"`
}

func (r *LoginRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
