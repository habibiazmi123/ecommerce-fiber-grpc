package repository

import (
	"errors"

	"github.com/gosimple/slug"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/utils"
	"gorm.io/gorm"
)

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *categoryRepository {
	return &categoryRepository{
		db: db,
	}
}

func (r *categoryRepository) FindAll() (*[]models.Category, error) {
	var categories []models.Category

	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}

	return &categories, nil
}

func (r *categoryRepository) Create(request *category.CreateCategoryRequest) (*models.Category, error) {
	var category models.Category

	if err := r.db.Where("LOWER(TRIM(name)) = ?", utils.SanitizeInput(request.Name)).First(&category).Error; err == nil {
		return &category, errors.New("category it's already exists")
	}

	slugCategory := slug.Make(request.Name)

	category.Name = request.Name
	category.SlugCategory = slugCategory
	category.ImageCategory = request.FilePath

	if err := r.db.Create(&category).Error; err != nil {
		return nil, errors.New("error creating category")
	}

	return &category, nil
}

func (r *categoryRepository) FindById(id uint) (*models.Category, error) {
	var category models.Category

	if err := r.db.First(&category, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	return &category, nil
}

func (r *categoryRepository) FindBySlug(slug string) (*models.Category, error) {
	var category models.Category

	if err := r.db.Where("slug_category", slug).First(&category).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	return &category, nil
}

func (r *categoryRepository) Update(request *category.UpdateCategoryRequest) (*models.Category, error) {
	category, err := r.FindById(request.ID)
	if err != nil {
		return nil, err
	}

	slugCategory := slug.Make(request.Name)

	category.Name = request.Name
	category.SlugCategory = slugCategory

	if request.FilePath != "" {
		category.ImageCategory = request.FilePath
	}

	if err := r.db.Updates(&category).Error; err != nil {
		return nil, errors.New("failed to update category")
	}

	return category, nil
}

func (r *categoryRepository) Delete(id uint) (*models.Category, error) {
	category, err := r.FindById(id)
	if err != nil {
		return nil, err
	}

	if err := r.db.Delete(&category).Error; err != nil {
		return nil, errors.New("failed to delete category")
	}

	return category, nil
}
