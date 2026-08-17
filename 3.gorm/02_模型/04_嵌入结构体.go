/*
本节：嵌入结构体

学什么
  匿名嵌入会把字段提升到父结构体；这就是第四章 Base 的写法。

语法
  type Base struct {
      ID        uint `gorm:"primaryKey"`
      CreatedAt time.Time
      UpdatedAt time.Time
      DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
  }
  type User struct {
      Base                 // 匿名嵌入：ID 等字段提升到 User
      Username string
  }
  type Blog struct {
      Author Author `gorm:"embedded;embeddedPrefix:author_"`
  }

掌握
  1. 匿名嵌入 ≈ 把 Base 字段抄进 User，表仍是一张 users
  2. 带名字段默认当关联，要摊进同一张表需 gorm:"embedded"
  3. embeddedPrefix 给摊开的列加前缀，避免列名冲突

关键点
  - 第四章不用 gorm.Model，而用自己的 Base，便于统一 json 标签（DeletedAt 用 json:"-"）
  - 嵌入不是继承：没有多态，只是字段提升
  - 不要把 Has Many 的切片写成 embedded

对照：https://gorm.io/zh_CN/docs/models.html#嵌入结构体
第四章：4.project/internal/model/base.go
*/
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Base 对齐 4.project/internal/model/base.go。
type Base struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// User 匿名嵌入 Base：users 表含 id/created_at/updated_at/deleted_at/username。
type User struct {
	Base
	Username string `gorm:"size:64;not null"`
}

// Author 将被嵌入 Blog，不是独立一张表。
type Author struct {
	Name  string
	Email string
}

// Blog 使用 embedded + 前缀：列变成 author_name / author_email。
type Blog struct {
	ID     uint
	Title  string
	Author Author `gorm:"embedded;embeddedPrefix:author_"`
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}, &Blog{}); err != nil {
		log.Fatal(err)
	}

	u := User{Username: "alice"}
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("匿名嵌入后 User.ID=%d User.Username=%s（ID 来自 Base）\n", u.ID, u.Username)

	b := Blog{Title: "GORM 嵌入", Author: Author{Name: "bob", Email: "bob@example.com"}}
	if err := db.Create(&b).Error; err != nil {
		log.Fatal(err)
	}
	var got Blog
	if err := db.First(&got, b.ID).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("embedded 读回 Title=%s Author.Name=%s Author.Email=%s\n",
		got.Title, got.Author.Name, got.Author.Email)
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
  go run "02_模型/04_嵌入结构体.go"

预期：users 含 Base 各列；blogs 含 author_name、author_email；读回嵌套 Author。
小练习：把 User 里的 Base 改成 Named Base `gorm:"embedded"`，确认行为相同。
*/
