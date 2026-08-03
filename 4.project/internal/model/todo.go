package model

// Todo 待办表，归属某个用户。
type Todo struct {
	Base
	UserID uint   `json:"user_id" gorm:"not null;index"`
	Title  string `json:"title" gorm:"size:200;not null"`
	Done   bool   `json:"done" gorm:"not null;default:false"`

	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// CreateTodoInput 创建待办请求体。
type CreateTodoInput struct {
	UserID uint   `json:"user_id" binding:"required,min=1"`
	Title  string `json:"title" binding:"required,min=1,max=200"`
	Done   bool   `json:"done"`
}

// UpdateTodoInput 更新待办请求体。
type UpdateTodoInput struct {
	Title *string `json:"title" binding:"omitempty,min=1,max=200"`
	Done  *bool   `json:"done"`
}

// SetTodoDoneInput PATCH /todos/:id/done 专用。
type SetTodoDoneInput struct {
	Done bool `json:"done"`
}
