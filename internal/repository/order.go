package repository

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/order"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"gorm.io/gorm"
)

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *orderRepository {
	return &orderRepository{
		db: db,
	}
}

func (r *orderRepository) FindAll() (*[]models.Order, error) {
	var orders []models.Order

	if err := r.db.Find(&orders).Error; err != nil {
		return nil, err
	}

	return &orders, nil
}

func (r *orderRepository) Create(request *order.CreateOrderRequest) (*models.Order, error) {
	tx := r.db.Begin()

	var userModel models.User

	totalPrice, err := strconv.Atoi(request.TotalPrice)
	if err != nil {
		return nil, errors.New("error convert string to int")
	}

	if err := tx.First(&userModel, request.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	orderCreate := models.Order{
		UserID:         userModel.ID,
		Name:           request.Name,
		Phone:          request.Phone,
		Courier:        request.Courier,
		Email:          userModel.Email,
		ShippingMethod: request.ShippingMethod,
		ShippingCost:   request.ShippingCost,
		TotalProduct:   request.TotalProduct,
		TotalPrice:     totalPrice,
		TransactionID:  uuid.New().String(),
	}

	if err := tx.Create(&orderCreate).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	shippingAddress := models.ShippingAddress{
		Address:  request.ShippingAddress.Address,
		Province: request.ShippingAddress.Province,
		City:     request.ShippingAddress.City,
		Country:  request.ShippingAddress.Country,
		OrderID:  orderCreate.ID,
	}

	if err := tx.Create(&shippingAddress).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	for _, item := range request.CartItems {
		var product models.Product
		if err := tx.First(&product, item.ProductID).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("product id %d not found", item.ProductID)
		}

		orderItem := models.OrderItems{
			Name:     product.Name,
			Quantity: item.Quantity,
			Price:    product.Price,
			OrderID:  orderCreate.ID,
		}

		if err := tx.Create(&orderItem).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	tx.Commit()
	return &orderCreate, nil
}

func (r *orderRepository) FindByUser(userID uint) (*[]models.Order, error) {
	var orders []models.Order

	if err := r.db.Where("user_id = ?", userID).Find(&orders).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &orders, nil
}

func (r *orderRepository) FindById(orderId uint) (*models.Order, error) {
	var order models.Order

	if err := r.db.Preload("OrderItems").Preload("ShippingAddress").First(&order, orderId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("order not found")
		}
		return nil, err
	}

	return &order, nil
}

func (r *orderRepository) CountOrder() (int, error) {
	var order models.Order
	var totalOrder int64

	r.db.Model(&order).Count(&totalOrder)

	return int(totalOrder), nil
}

func (r *orderRepository) CalculateYearlyRevenue() ([]int, error) {
	var order models.Order

	var yearlyRevenue []int

	for month := 1; month <= 12; month++ {
		var totalRevenue int

		start := time.Date(time.Now().Year(), time.Month(month), 1, 0, 0, 0, 0, time.Local)
		end := start.AddDate(0, 1, 0).Add(-time.Second)

		r.db.Model(order).Select("COALESCE(SUM(total_price), 0)").Where("created_at BETWEEN ? AND ?", start, end).Scan(&totalRevenue)

		yearlyRevenue = append(yearlyRevenue, totalRevenue)
	}

	return yearlyRevenue, nil
}

func (r *orderRepository) SumTotalPrice() (int, error) {
	var order models.Order
	var totalPrice int64

	r.db.Model(&order).Select("COALESCE(SUM(total_price), 0)").Scan(&totalPrice)

	return int(totalPrice), nil
}
