package auth

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type RegisterRequest struct {
	Name            string `form:"name" json:"name" validate:"required"`
	Email           string `form:"email" json:"email" validate:"required,email"`
	Password        string `form:"password" json:"password" validate:"required"`
	ConfirmPassword string `form:"confirm_password" json:"confirm_password" validate:"required,eqfield=Password"`
}

func (r *RegisterRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
