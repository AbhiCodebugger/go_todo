package repository

import (
	"todo/contracts"
	"todo/models"

	"gorm.io/gorm"
)

type UserRepositoryImp struct {
	db *gorm.DB
}

// compile-time interface check
var _ contracts.UserRepository = (*UserRepositoryImp)(nil)

func NewUserRepository(db *gorm.DB) *UserRepositoryImp {
	return &UserRepositoryImp{
		db: db,
	}
}

func (r *UserRepositoryImp) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepositoryImp) GetUserByEmail(email string) (*models.User, error) {
	var user models.User

	err := r.db.Where("email = ?", email).First(&user).Error

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImp) GetUserByID(id uint) (*models.User, error) {
	var user models.User

	err := r.db.First(&user, id).Error

	if err != nil {
		return nil, err
	}
	return &user, nil
}
