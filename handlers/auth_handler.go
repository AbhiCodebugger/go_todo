package handlers

import (
	"net/http"
	"todo/dto"
	internalerror "todo/internal_error"
	"todo/services"
	"todo/utils"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService *services.UserService
}

func NewAuthHandler(userService *services.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var request dto.RegisterRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(err)
		return
	}
	user, err := h.userService.Register(
		request.Name,
		request.Email,
		request.Password,
	)
	if err != nil {
		c.Error(err)
		return
	}
	utils.Success(c, http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request dto.LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(err)
		return
	}
	response, err := h.userService.Login(
		request.Email,
		request.Password,
	)
	if err != nil {
		c.Error(err)
		return
	}
	utils.Success(c, http.StatusOK, response)
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userId, exist := c.Get("user_id")
	if !exist {
		c.Error(internalerror.ErrUnauthorized)
		return
	}
	uid := userId.(uint)
	user, err := h.userService.GetCurrentUser(uid)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(
		http.StatusOK,
		user,
	)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}
	accessToken, err := h.userService.RefreshAccessToken(req.RefreshToken)

	if err != nil {
		c.Error(err)
		return
	}
	response := dto.RefreshTokenResponse{
		AccessToken: accessToken,
	}
	utils.Success(c, http.StatusOK, response)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	err := h.userService.Logout(req.RefreshToken)
	if err != nil {
		c.Error(err)
		return
	}
	utils.Success(c, http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}
