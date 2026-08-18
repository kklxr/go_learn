package model

// User 用户表。本阶段增加 PasswordHash：只入库、不进 JSON。
type User struct {
	Base
	Username     string `json:"username" gorm:"size:64;not null;uniqueIndex"`
	Email        string `json:"email" gorm:"size:128;not null;uniqueIndex"`
	PasswordHash string `json:"-" gorm:"size:255;not null;default:''"` // json:"-" 防止接口泄漏哈希

	// 关联：一个用户有多篇文章与多条待办（Preload 时使用）
	Articles []Article `json:"articles,omitempty" gorm:"foreignKey:UserID"`
	Todos    []Todo    `json:"todos,omitempty" gorm:"foreignKey:UserID"`
}

// RegisterInput 注册请求体。密码明文只在这一跳出现，入库前必须哈希。
type RegisterInput struct {
	Username string `json:"username" binding:"required,min=2,max=64"`
	Email    string `json:"email" binding:"required,email,max=128"`
	Password string `json:"password" binding:"required,min=8,max=72"` // bcrypt 上限 72 字节
}

// LoginInput 登录请求体。故意不区分「用户不存在」和「密码错误」。
type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RefreshInput 用 Refresh Token 换一对新 Token。
type RefreshInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// TokenResponse 登录/注册/刷新的统一返回。expires_in 单位秒，方便前端倒计时。
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	User         *User  `json:"user"`
}

// UpdateUserInput 更新用户请求体（指针字段表示可选更新）。本阶段不改密码，留给练习。
type UpdateUserInput struct {
	Username *string `json:"username" binding:"omitempty,min=2,max=64"`
	Email    *string `json:"email" binding:"omitempty,email,max=128"`
}
