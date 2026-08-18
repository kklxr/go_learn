package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Token 类型写进 payload，防止把 Refresh Token 当 Access Token 用。
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"

	// Gin Context 键：鉴权中间件 Set，Handler 再 Get。
	ContextUserID   = "user_id"
	ContextUsername = "username"
)

// Claims 自定义 JWT 载荷。RegisteredClaims 提供 exp/iat/nbf 等标准字段。
type Claims struct {
	UserID    uint   `json:"uid"`
	Username  string `json:"username"`
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

// Manager 负责签发与解析 JWT。密钥只留在服务端，永远不要下发给前端。
type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewManager 构造 JWT 管理器。secret 至少 32 字节，生产必须用环境变量注入随机串。
func NewManager(secret string, accessTTL, refreshTTL time.Duration) *Manager {
	return &Manager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

// AccessTTL 供登录响应里的 expires_in 使用。
func (m *Manager) AccessTTL() time.Duration {
	return m.accessTTL
}

// IssuePair 一次签发 Access + Refresh。Access 短命，Refresh 长命。
func (m *Manager) IssuePair(userID uint, username string) (access, refresh string, err error) {
	access, err = m.issue(userID, username, TokenTypeAccess, m.accessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, err = m.issue(userID, username, TokenTypeRefresh, m.refreshTTL)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (m *Manager) issue(userID uint, username, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:    userID,
		Username:  username,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			// 学习项目用 HS256 对称密钥即可；非对称 RS256 适合多服务验签。
			Issuer: "go-learn-jwt",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("签发 JWT 失败: %w", err)
	}
	return signed, nil
}

// Parse 校验签名、过期时间，并要求 typ 与 expectedType 一致。
func (m *Manager) Parse(tokenString, expectedType string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		// 拒绝 alg=none 或被改成非 HMAC 的算法混淆攻击。
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("不支持的签名算法: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errTokenExpired
		}
		return nil, errTokenInvalid
	}
	if !token.Valid {
		return nil, errTokenInvalid
	}
	if claims.TokenType != expectedType {
		return nil, errTokenType
	}
	if claims.UserID == 0 {
		return nil, errTokenInvalid
	}
	return claims, nil
}

var (
	errTokenExpired = errors.New("token expired")
	errTokenInvalid = errors.New("token invalid")
	errTokenType    = errors.New("token type mismatch")
)

// 导出给 middleware 做错误分类，避免把 jwt 包泄漏到 HTTP 层。
func IsExpired(err error) bool { return errors.Is(err, errTokenExpired) }
func IsTypeMismatch(err error) bool {
	return errors.Is(err, errTokenType)
}
