package repository

import (
	"errors"

	"go_learn/project/internal/model"

	"gorm.io/gorm"
)

// TodoFilter 待办列表查询条件。
type TodoFilter struct {
	UserID *uint
	Done   *bool
}

// TodoRepository 待办表数据访问。
type TodoRepository struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) Create(todo *model.Todo) error {
	return r.db.Create(todo).Error
}

func (r *TodoRepository) GetByID(id uint) (*model.Todo, error) {
	var todo model.Todo
	err := r.db.Preload("User").First(&todo, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &todo, err
}

func (r *TodoRepository) List(limit, offset int, filter TodoFilter) (PageResult[model.Todo], error) {
	var todos []model.Todo
	var total int64

	q := r.db.Model(&model.Todo{})
	if filter.UserID != nil {
		q = q.Where("user_id = ?", *filter.UserID)
	}
	if filter.Done != nil {
		q = q.Where("done = ?", *filter.Done)
	}

	if err := q.Count(&total).Error; err != nil {
		return PageResult[model.Todo]{}, err
	}
	if err := q.Preload("User").Order("id DESC").Limit(limit).Offset(offset).Find(&todos).Error; err != nil {
		return PageResult[model.Todo]{}, err
	}
	return PageResult[model.Todo]{Items: todos, Total: total}, nil
}

func (r *TodoRepository) Update(todo *model.Todo) error {
	return r.db.Save(todo).Error
}

func (r *TodoRepository) Delete(id uint) error {
	return r.db.Delete(&model.Todo{}, id).Error
}
