package repository

import (
	"todo/contracts"
	"todo/models"

	"gorm.io/gorm"
)

type AuditRepositoryImp struct {
	db *gorm.DB
}

var _ contracts.AuditRepository = (*AuditRepositoryImp)(nil)

func NewAuditRepository(db *gorm.DB) contracts.AuditRepository {
	return &AuditRepositoryImp{
		db: db,
	}
}

func (r *AuditRepositoryImp) CreateTx(tx *gorm.DB, log *models.AuditLog) error {
	return tx.Create(log).Error
}
