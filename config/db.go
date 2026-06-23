package config

import (
	"fmt"
	"todo/logger"
	"todo/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() error {
	host := GetEnv("DB_HOST")
	port := GetEnv("DB_PORT")
	user := GetEnv("DB_USER")
	password := GetEnv("DB_PASSWORD")
	dbName := GetEnv("DB_NAME")
	sslMode := GetEnv("DB_SSLMODE")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", host, user, password, dbName, port, sslMode)

	db, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{},
	)

	if err != nil {
		return err
	}
	err = db.AutoMigrate(&models.Todo{}, &models.User{}, &models.AuditLog{}, &models.RefreshToken{})

	if err != nil {
		return err
	}
	DB = db
	logger.Log.Info("Database connected")
	return nil
}
