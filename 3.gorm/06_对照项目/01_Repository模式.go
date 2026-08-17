/*
本节：Repository 模式

学什么
  把本课 CRUD API 收成 UserRepository，方法签名对齐第四章。

语法
  type UserRepository struct{ db *gorm.DB }
  func (r *UserRepository) Create(user *User) error
  func (r *UserRepository) GetByID(id uint) (*User, error)
  func (r *UserRepository) List(limit, offset int) (PageResult[User], error)
  func (r *UserRepository) Update(user *User) error
  func (r *UserRepository) Delete(id uint) error

掌握
  1. Service 不直接碰 *gorm.DB 细节，只调 Repository
  2. GetByID 找不到返回 nil, nil；真错误才往上抛
  3. List = Count + Order + Limit + Offset

关键点
  - 这是 4.project/internal/repository/user.go 的缩小版（无 HTTP）
  - 学完对照原文件，应能逐行看懂
  - 不要在 Repository 里写 gin.Context JSON

对照：4.project/internal/repository/user.go
*/
package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	gorm.Model
	Username string `gorm:"size:64;not null;uniqueIndex"`
	Email    string `gorm:"size:128;not null;uniqueIndex"`
}

type PageResult[T any] struct {
	Items []T
	Total int64
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByID(id uint) (*User, error) {
	var user User
	err := r.db.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) List(limit, offset int) (PageResult[User], error) {
	var users []User
	var total int64
	q := r.db.Model(&User{})
	if err := q.Count(&total).Error; err != nil {
		return PageResult[User]{}, err
	}
	if err := q.Order("id ASC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return PageResult[User]{}, err
	}
	return PageResult[User]{Items: users, Total: total}, nil
}

func (r *UserRepository) Update(user *User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&User{}, id).Error
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	repo := NewUserRepository(db)

	u := &User{Username: "alice", Email: "alice@example.com"}
	if err := repo.Create(u); err != nil {
		log.Fatal(err)
	}
	_ = repo.Create(&User{Username: "bob", Email: "bob@example.com"})

	got, err := repo.GetByID(u.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("GetByID: %+v\n", got.Username)

	missing, err := repo.GetByID(999)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("GetByID 999 is nil: %v\n", missing == nil)

	page, err := repo.List(10, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("List total=%d items=%d\n", page.Total, len(page.Items))

	got.Email = "alice2@example.com"
	if err := repo.Update(got); err != nil {
		log.Fatal(err)
	}
	if err := repo.Delete(got.ID); err != nil {
		log.Fatal(err)
	}
	after, _ := repo.GetByID(got.ID)
	fmt.Printf("软删后 GetByID 为 nil: %v\n", after == nil)
}

func mustOpen() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	return db
}

/*
运行：
  go run "06_对照项目/01_Repository模式.go"

预期：创建两个用户；List total=2；软删后 GetByID 为 nil。
小练习：打开 4.project/internal/repository/user.go，逐方法对照本课。
*/
