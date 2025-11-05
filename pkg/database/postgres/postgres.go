package postgres

import (
	"fmt"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/logger"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLog "gorm.io/gorm/logger"
)

func NewClient() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		viper.GetString("DB_HOST"),
		viper.GetString("DB_PORT"),
		viper.GetString("DB_USER"),
		viper.GetString("DB_PASSWORD"),
		viper.GetString("DB_NAME"),
		viper.GetString("DB_SSL_MODE"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLog.Default.LogMode(gormLog.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed error connect to database")
	}

	err = db.AutoMigrate(
		&models.Category{},
		&models.User{},
		&models.Product{},
		&models.Review{},
		&models.Order{},
		&models.OrderItems{},
		&models.ShippingAddress{},
	)

	if err != nil {
		logger.Error("Connecting database: ", zap.Error(err))
		return nil, fmt.Errorf("failed migration to database")
	}

	return db, nil
}
