package midtrans

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type CreateMidtransRequest struct {
	GrossAmount int    `json:"gross_amount"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
}

func (r *CreateMidtransRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
