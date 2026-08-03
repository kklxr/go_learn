package model

// Article 文章表，归属某个用户。
type Article struct {
	Base
	UserID  uint   `json:"user_id" gorm:"not null;index"`
	Title   string `json:"title" gorm:"size:200;not null"`
	Content string `json:"content" gorm:"type:text;not null"`

	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// CreateArticleInput 创建文章请求体。
type CreateArticleInput struct {
	UserID  uint   `json:"user_id" binding:"required,min=1"`
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required"`
}

// UpdateArticleInput 更新文章请求体。
type UpdateArticleInput struct {
	Title   *string `json:"title" binding:"omitempty,min=1,max=200"`
	Content *string `json:"content" binding:"omitempty"`
}
