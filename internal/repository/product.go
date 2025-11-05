package repository

import (
	"errors"
	"fmt"

	"github.com/gosimple/slug"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/product"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *productRepository {
	return &productRepository{
		db: db,
	}
}

func (r *productRepository) FindAll() (*[]models.Product, error) {
	var products []models.Product

	if err := r.db.Find(&products).Error; err != nil {
		return nil, err
	}

	return &products, nil
}

func (r *productRepository) FindBySlug(slug string) (*models.Product, error) {
	var product models.Product

	if err := r.db.Where("slug_product = ?", slug).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("product not found")
		}
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) FindById(id uint) (*models.Product, error) {
	var product models.Product

	if err := r.db.First(&product, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("product not found")
		}
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) Create(request *product.CreateProductRequest) (*models.Product, error) {
	var product models.Product

	product.Name = request.Name
	product.Description = request.Description
	product.SlugProduct = slug.Make(request.Name)
	product.ImageProduct = request.FilePath
	product.Price = request.Price
	product.Weight = request.Weight
	product.Brand = request.Brand
	product.CategoryID = uint(request.CategoryID)
	product.CountInStock = request.CountInStock
	product.Rating = float64(request.Rating)

	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to create product: %w", tx.Error)
	}

	if err := tx.Create(&product).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create product: %w", tx.Error)
	}

	tx.Commit()
	return &product, nil
}

func (r *productRepository) UpdateQuantity(id uint, quantity int) (bool, error) {
	product, err := r.FindById(id)
	if err != nil {
		return false, err
	}

	product.CountInStock = quantity

	if err := r.db.Save(&product).Error; err != nil {
		return false, fmt.Errorf("failed to update quantity")
	}

	return false, fmt.Errorf("failed to update quantity")
}

func (r *productRepository) Update(request *product.UpdateProductRequest) (*models.Product, error) {
	product, err := r.FindById(request.ID)
	if err != nil {
		return nil, err
	}

	product.Name = request.Name
	product.SlugProduct = slug.Make(request.Name)
	product.ImageProduct = request.FilePath
	product.Description = request.Description
	product.Price = request.Price
	product.Brand = request.Brand
	product.Weight = request.Weight
	product.CategoryID = uint(request.CategoryID)
	product.Brand = request.Brand
	product.CountInStock = request.CountInStock
	product.Rating = float64(request.Rating)

	if err := r.db.Updates(&product).Error; err != nil {
		return nil, fmt.Errorf("failed to update product")
	}

	return product, nil
}

func (r *productRepository) Delete(id uint) (*models.Product, error) {
	product, err := r.FindById(id)
	if err != nil {
		return nil, err
	}

	if err := r.db.Delete(&product).Error; err != nil {
		return nil, fmt.Errorf("failed to delete product")
	}

	return product, nil
}

func (r *productRepository) CountProduct() (int, error) {
	var total int64
	if err := r.db.Model(&models.Product{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return int(total), nil
}
