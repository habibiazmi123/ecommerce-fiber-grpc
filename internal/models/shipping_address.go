package models

import "gorm.io/gorm"

type ShippingAddress struct {
	gorm.Model
	Address  string `json:"address"`
	Province string `json:"province"`
	City     string `json:"city"`
	Country  string `json:"country"`
	OrderID  uint   `json:"order_id"`
}
