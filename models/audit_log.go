package models

import "gorm.io/gorm"

type AuditLog struct {
	gorm.Model

	UserID  uint   `json:"user_id"`
	Action  string `json:"action"`
	Message string `json:"message"`
}
