package review

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type CreateReviewRequest struct {
	UserID    uint   `json:"user_id" validate:"required"`
	ProductID uint   `form:"product_id" json:"product_id" validate:"required"`
	Rating    int    `form:"rating" json:"rating" validate:"required"`
	Comment   string `form:"comment" json:"comment" validate:"required"`
}

func (r *CreateReviewRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
