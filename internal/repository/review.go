package repository

import (
	"errors"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/review"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"gorm.io/gorm"
)

type reviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *reviewRepository {
	return &reviewRepository{
		db: db,
	}
}

func (r *reviewRepository) FindAll() (*[]models.Review, error) {
	var reviews []models.Review

	if err := r.db.Preload("User").Find(&reviews).Error; err != nil {
		return nil, err
	}

	return &reviews, nil
}

func (r *reviewRepository) Create(request *review.CreateReviewRequest) (*models.Review, error) {
	var product models.Product
	var user models.User
	var review models.Review

	if err := r.db.Where("id = ?", request.UserID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if err := r.db.Where("id = ?", request.ProductID).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	if err := r.db.Where("user_id = ? AND product_id = ?", request.UserID, request.ProductID).First(&review).Error; err == nil {
		return nil, errors.New("review already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var newReview models.Review
	err := r.db.Transaction(func(tx *gorm.DB) error {
		newReview = models.Review{
			Name:      user.Name,
			UserID:    request.UserID,
			Rating:    request.Rating,
			Comment:   request.Comment,
			ProductID: request.ProductID,
		}

		if err := tx.Create(&newReview).Error; err != nil {
			return err
		}

		var reviews []models.Review
		if err := tx.Where("product_id = ?", request.ProductID).Find(&reviews).Error; err != nil {
			return err
		}

		totalRating := 0
		for _, r := range reviews {
			totalRating += r.Rating
		}

		avgRating := float64(totalRating) / float64(len(reviews))
		if err := tx.Model(&product).Update("rating", avgRating).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if err := r.db.Preload("User").First(&newReview, newReview.ID).Error; err != nil {
		return nil, err
	}

	return &newReview, nil
}

func (r *reviewRepository) FindById(id uint) (*models.Review, error) {
	var review models.Review

	if err := r.db.First(&review, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("review not found")
		}
		return nil, err
	}

	return &review, nil
}
