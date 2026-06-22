package models

import "gorm.io/gorm"

type Todo struct {
	gorm.Model

	Title       string `json:"title"`
	Description string `json:"description"`

	Completed bool `json:"completed"`
	Favourite bool `json:"favourite"`

	CreatedBy string `json:"created_by"`

	UserID uint `json:"user_id" gorm:"index"`
	User   User `gorm:"foreignKey:UserID"`
}
