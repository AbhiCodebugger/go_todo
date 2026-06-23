package contracts

import "todo/models"

type RefreshTokenRepository interface {
	Create(token *models.RefreshToken) error
	FindByToken(token string) (*models.RefreshToken, error)
	Update(token *models.RefreshToken) error
}
