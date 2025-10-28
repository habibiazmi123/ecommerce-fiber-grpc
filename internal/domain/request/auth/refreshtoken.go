package auth

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type RefreshTokenRequest struct {
	RefreshToken string `form:"refresh_token" json:"refresh_token" validate:"required"`
}

func (r *RefreshTokenRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
