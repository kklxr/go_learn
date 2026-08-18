package handler

import (
	"go_learn/jwt/internal/apperror"
	"go_learn/jwt/internal/model"
	"go_learn/jwt/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler 注册、登录、刷新 Token、查看当前用户。
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var in model.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	out, err := h.svc.Register(in)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	Created(c, out)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var in model.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	out, err := h.svc.Login(in)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, out)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var in model.RefreshInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	out, err := h.svc.Refresh(in.RefreshToken)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, out)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	user, err := h.svc.Me(userID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, user)
}
