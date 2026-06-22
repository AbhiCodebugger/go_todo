package models

import "gorm.io/gorm"

type User struct {
	gorm.Model // adds id, createdAt.... automatically

	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	Password string `json:"-"`
	Todo     []Todo
}
