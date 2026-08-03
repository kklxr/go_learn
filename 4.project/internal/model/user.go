package model

// User 用户表。第一阶段不含密码字段，JWT 阶段再补充。
type User struct {
	Base
	Username string `json:"username" gorm:"size:64;not null;uniqueIndex"`
	Email    string `json:"email" gorm:"size:128;not null;uniqueIndex"`

	// 关联：一个用户有多篇文章与多条待办（Preload 时使用）
	Articles []Article `json:"articles,omitempty" gorm:"foreignKey:UserID"`
	Todos    []Todo    `json:"todos,omitempty" gorm:"foreignKey:UserID"`
}

// CreateUserInput 创建用户请求体。
type CreateUserInput struct {
	Username string `json:"username" binding:"required,min=2,max=64"`
	Email    string `json:"email" binding:"required,email,max=128"`
}

// UpdateUserInput 更新用户请求体（指针字段表示可选更新）。
type UpdateUserInput struct {
	Username *string `json:"username" binding:"omitempty,min=2,max=64"`
	Email    *string `json:"email" binding:"omitempty,email,max=128"`
}
