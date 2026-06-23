package services

import (
	"strings"
	"time"
	"todo/contracts"
	"todo/dto"
	internalerror "todo/internal_error"
	"todo/models"
	"todo/utils"

	"github.com/google/uuid"
)

type UserService struct {
	repo             contracts.UserRepository
	refreshTokenRepo contracts.RefreshTokenRepository
}

func NewUserService(repo contracts.UserRepository, refreshTokenRepo contracts.RefreshTokenRepository) *UserService {
	return &UserService{
		repo:             repo,
		refreshTokenRepo: refreshTokenRepo,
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
	refreshToken := uuid.New().String()
	refreshT := &models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
	}
	err = s.refreshTokenRepo.Create(refreshT)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}

func (s *UserService) GetCurrentUser(userId uint) (*models.User, error) {
	user, err := s.repo.GetUserByID(userId)
	if err != nil {
		return nil, err
	}
	return user, nil
}
func (s *UserService) RefreshAccessToken(refreshToken string) (string, error) {

	token, err := s.refreshTokenRepo.FindByToken(refreshToken)

	if err != nil {
		return "", internalerror.ErrUnauthorized
	}
	if token.Revoked {
		return "", internalerror.ErrUnauthorized
	}
	if token.ExpiresAt.Before(time.Now()) {
		return "", internalerror.ErrUnauthorized
	}
	accessToken, err := utils.GenerateToken(token.UserID)

	if err != nil {
		return "", err
	}
	return accessToken, nil
}

func (s *UserService) Logout(refreshToken string) error {
	token, err := s.refreshTokenRepo.FindByToken(refreshToken)
	if err != nil {
		return internalerror.ErrUnauthorized
	}
	token.Revoked = true
	err = s.refreshTokenRepo.Update(token)
	if err != nil {
		return err
	}
	return nil
}
