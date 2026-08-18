// Package repository 封装 GORM 数据库操作，Service 层不直接依赖 *gorm.DB 细节。
package repository

import (
	"errors"

	"go_learn/jwt/internal/model"

	"gorm.io/gorm"
)

// PageResult 分页查询通用结果。
type PageResult[T any] struct {
	Items []T
	Total int64
}

// UserRepository 用户表数据访问。
type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

// GetByUsername 登录用：按用户名精确查找。
func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) List(limit, offset int) (PageResult[model.User], error) {
	var users []model.User
	var total int64

	q := r.db.Model(&model.User{})
	if err := q.Count(&total).Error; err != nil {
		return PageResult[model.User]{}, err
	}
	if err := q.Order("id ASC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return PageResult[model.User]{}, err
	}
	return PageResult[model.User]{Items: users, Total: total}, nil
}

func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// Delete 软删除：GORM 会把 deleted_at 设为当前时间。
func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

func (r *UserRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
