package config

import (
	"fmt"
	"todo/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() error {
	dbName := GetEnv("DB_NAME")
	db, err := gorm.Open(
		sqlite.Open(dbName),
		&gorm.Config{},
	)

	if err != nil {
		return nil
	}
	err = db.AutoMigrate(&models.Todo{}, &models.User{})

	if err != nil {
		return nil
	}
	DB = db
	fmt.Println("Database Connected")
	return nil
}
