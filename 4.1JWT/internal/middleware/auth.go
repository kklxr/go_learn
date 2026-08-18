// Package middleware 放置 Gin 中间件。鉴权中间件只做「验票」，业务归属判断仍在 Service。
package middleware

import (
	"strings"

	"go_learn/jwt/internal/apperror"
	"go_learn/jwt/internal/auth"

	"github.com/gin-gonic/gin"
)

// AuthRequired 校验 Authorization: Bearer <access_token>，通过后把 uid 写入 Context。
// 失败时 c.Error + Abort，由全局 ErrorHandler 写成统一信封（401）。
func AuthRequired(jwtMgr *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		token, ok := parseBearer(raw)
		if !ok {
			_ = c.Error(apperror.ErrUnauthorized.WithMessage("缺少 Authorization: Bearer <token>"))
			c.Abort()
			return
		}

		claims, err := jwtMgr.Parse(token, auth.TokenTypeAccess)
		if err != nil {
			msg := "无效的 Access Token"
			switch {
			case auth.IsExpired(err):
				msg = "Access Token 已过期，请使用 Refresh Token 换新"
			case auth.IsTypeMismatch(err):
				msg = "请使用 Access Token，Refresh Token 只能调用 /auth/refresh"
			}
			_ = c.Error(apperror.ErrUnauthorized.WithMessage(msg))
			c.Abort()
			return
		}

		// 与 3.gin 自定义中间件的 c.Set / MustGet 同一套路。
		c.Set(auth.ContextUserID, claims.UserID)
		c.Set(auth.ContextUsername, claims.Username)
		c.Next()
	}
}

// parseBearer 只接受 "Bearer xxx"，大小写不敏感。
func parseBearer(header string) (string, bool) {
	header = strings.TrimSpace(header)
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}
	return token, true
}

// UserID 从 Context 取出当前登录用户 ID。受保护路由在 AuthRequired 之后调用。
func UserID(c *gin.Context) (uint, bool) {
	v, exists := c.Get(auth.ContextUserID)
	if !exists {
		return 0, false
	}
	id, ok := v.(uint)
	return id, ok
}
