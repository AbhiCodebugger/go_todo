package repository

import (
	"todo/contracts"
	"todo/models"

	"gorm.io/gorm"
)

type RefreshTokenRepositoryImp struct {
	db *gorm.DB
}

var _ contracts.RefreshTokenRepository = (*RefreshTokenRepositoryImp)(nil)

func NewRefreshTokenRepository(db *gorm.DB) contracts.RefreshTokenRepository {
	return &RefreshTokenRepositoryImp{
		db: db,
	}
}
func (r *RefreshTokenRepositoryImp) Create(token *models.RefreshToken) error {
	return r.db.Create(token).Error
}
func (r *RefreshTokenRepositoryImp) FindByToken(token string) (*models.RefreshToken, error) {

	var refreshToken models.RefreshToken

	err := r.db.Where("token = ?", token).First(&refreshToken).Error

	return &refreshToken, err
}

func (r *RefreshTokenRepositoryImp) Update(token *models.RefreshToken) error {
	return r.db.Save(token).Error
}
