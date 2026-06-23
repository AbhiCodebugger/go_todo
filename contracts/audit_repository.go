package contracts

import (
	"todo/models"

	"gorm.io/gorm"
)

type AuditRepository interface {
	CreateTx(tx *gorm.DB, log *models.AuditLog) error
}
