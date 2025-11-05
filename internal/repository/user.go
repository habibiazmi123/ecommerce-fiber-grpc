package repository

import (
	"errors"
	"fmt"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/utils"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *userRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) FindAll() (*[]models.User, error) {
	var users []models.User

	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}

	return &users, nil
}

func (r *userRepository) Create(request *auth.RegisterRequest) (*models.User, error) {
	var user models.User

	user.Name = request.Name
	user.Email = request.Email
	user.Password = request.Password

	if err := r.db.Create(&user).Error; err != nil {
		return nil, errors.New("failed to create user")
	}

	return &user, nil
}

func (r *userRepository) FindById(id uint) (*models.User, error) {
	var user models.User

	if err := r.db.Find(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User

	if err := r.db.Where("LOWER(email) = ?", utils.SanitizeInput(email)).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user with email %s not found", email)
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) Update(updateUser *user.UpdateUserRequest) (*models.User, error) {
	user, err := r.FindById(updateUser.ID)
	if err != nil {
		return nil, err
	}

	user.Name = updateUser.Name
	user.Email = updateUser.Email
	user.Password = updateUser.Password

	if err := r.db.Updates(&user).Error; err != nil {
		return nil, errors.New("failed to update user")
	}

	return user, nil
}

func (r *userRepository) Delete(id uint) (*models.User, error) {
	user, err := r.FindById(id)
	if err != nil {
		return nil, err
	}

	if err := r.db.Delete(&user).Error; err != nil {
		return nil, errors.New("failed to delete user")
	}

	return user, nil
}

func (r *userRepository) CountUser() (int, error) {
	var user models.User
	var totalUser int64

	r.db.Model(&user).Count(&totalUser)

	return int(totalUser), nil
}
