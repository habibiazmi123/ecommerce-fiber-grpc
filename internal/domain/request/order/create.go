package order

import "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/validation"

type CartItemRequest struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Price    int    `json:"price"`
}

type ShippingAddressRequest struct {
	Address  string `json:"address"`
	Province string `json:"province"`
	City     string `json:"city"`
	Country  string `json:"country"`
}

type CreateOrderRequest struct {
	UserID          uint                   `json:"user_id"`
	Name            string                 `json:"name"`
	Phone           string                 `json:"phone"`
	Courier         string                 `json:"courier"`
	ShippingAddress ShippingAddressRequest `json:"shipping_address"`
	CartItems       []CartItemRequest      `json:"cart_items"`
	ShippingMethod  string                 `json:"shipping_method"`
	ShippingCost    int                    `json:"shipping_cost"`
	TotalProduct    string                 `json:"total_product"`
	TotalPrice      string                 `json:"total_price"`
}

func (r *CreateOrderRequest) Validate() []validation.ValidationError {
	return validation.Validate(r)
}
