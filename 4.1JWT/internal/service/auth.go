package service

import (
	"strings"

	"go_learn/jwt/internal/apperror"
	"go_learn/jwt/internal/auth"
	"go_learn/jwt/internal/model"
	"go_learn/jwt/internal/repository"
)

// AuthService 注册 / 登录 / 刷新 Token。密码校验与 JWT 签发都在这一层完成。
type AuthService struct {
	users *repository.UserRepository
	jwt   *auth.Manager
}

func NewAuthService(users *repository.UserRepository, jwtMgr *auth.Manager) *AuthService {
	return &AuthService{users: users, jwt: jwtMgr}
}

// Register 创建用户并立刻签发 Token，免去「注册完再登录」的多余一步。
func (s *AuthService) Register(in model.RegisterInput) (*model.TokenResponse, error) {
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, apperror.Internal("密码加密失败")
	}

	user := &model.User{
		Username:     strings.TrimSpace(in.Username),
		Email:        strings.TrimSpace(strings.ToLower(in.Email)),
		PasswordHash: hash,
	}
	if err := s.users.Create(user); err != nil {
		if isDuplicateKey(err) {
			return nil, apperror.ErrConflict.WithMessage("username 或 email 已存在")
		}
		return nil, err
	}
	return s.issueTokens(user)
}

// Login 校验用户名+密码。失败统一返回同一文案，避免被用来枚举账号。
func (s *AuthService) Login(in model.LoginInput) (*model.TokenResponse, error) {
	user, err := s.users.GetByUsername(strings.TrimSpace(in.Username))
	if err != nil {
		return nil, err
	}
	if user == nil || user.PasswordHash == "" {
		return nil, apperror.ErrUnauthorized.WithMessage("用户名或密码错误")
	}
	if err := auth.CheckPassword(user.PasswordHash, in.Password); err != nil {
		return nil, apperror.ErrUnauthorized.WithMessage("用户名或密码错误")
	}
	return s.issueTokens(user)
}

// Refresh 只接受 typ=refresh 的 Token，再签发一对新的 Access + Refresh。
// 注意：无存储的 JWT 无法真正吊销旧 Refresh；黑名单留给 Redis 阶段。
func (s *AuthService) Refresh(refreshToken string) (*model.TokenResponse, error) {
	claims, err := s.jwt.Parse(strings.TrimSpace(refreshToken), auth.TokenTypeRefresh)
	if err != nil {
		msg := "无效的 Refresh Token"
		if auth.IsExpired(err) {
			msg = "Refresh Token 已过期，请重新登录"
		} else if auth.IsTypeMismatch(err) {
			msg = "请使用 Refresh Token，不要把 Access Token 传到本接口"
		}
		return nil, apperror.ErrUnauthorized.WithMessage(msg)
	}

	user, err := s.users.GetByID(claims.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperror.ErrUnauthorized.WithMessage("用户不存在或已删除")
	}
	return s.issueTokens(user)
}

// Me 返回当前登录用户资料（不含密码哈希）。
func (s *AuthService) Me(userID uint) (*model.User, error) {
	user, err := s.users.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperror.ErrNotFound.WithMessage("用户不存在")
	}
	return user, nil
}

func (s *AuthService) issueTokens(user *model.User) (*model.TokenResponse, error) {
	access, refresh, err := s.jwt.IssuePair(user.ID, user.Username)
	if err != nil {
		return nil, apperror.Internal("签发 Token 失败")
	}
	return &model.TokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwt.AccessTTL().Seconds()),
		User:         user,
	}, nil
}
