package services

import (
	"strings"
	"todo/contracts"
	"todo/dto"
	internalerror "todo/internal_error"
	"todo/models"
	"todo/utils"
)

type UserService struct {
	repo contracts.UserRepository
}

func NewUserService(repo contracts.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) Register(name string, email string, password string) (*models.User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, internalerror.ErrInvalidName
	}
	if strings.TrimSpace(email) == "" {
		return nil, internalerror.ErrInvalidEmail
	}
	if strings.TrimSpace(password) == "" {
		return nil, internalerror.ErrInvalidPassword
	}

	existingUser, err := s.repo.GetUserByEmail(email)

	if err == nil && existingUser != nil {
		return nil, internalerror.ErrEmailAlreadyExists
	}

	hashedPassword, err := utils.HashPassword(password)

	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}
	println("HashedPass :", hashedPassword)
	err = s.repo.CreateUser(user)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Login(email string, password string) (*dto.LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return nil, internalerror.ErrInvalidCredentials
	}
	if !utils.CheckPassword(password, user.Password) {
		return nil, internalerror.ErrInvalidCredentials
	}
	token, err := utils.GenerateToken(user.ID)

	if err != nil {
		return nil, err
	}
	return &dto.LoginResponse{
		Token: token,
	}, nil
}

func (s *UserService) GetCurrentUser(userId uint) (*models.User, error) {
	user, err := s.repo.GetUserByID(userId)
	if err != nil {
		return nil, err
	}
	return user, nil
}
