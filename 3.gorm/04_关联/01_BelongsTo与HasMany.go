/*
本节：Belongs To 与 Has Many

学什么
  一对多两端怎么写：User has many Article；Article belongs to User。

语法
  type User struct {
      gorm.Model
      Articles []Article `gorm:"foreignKey:UserID"`
  }
  type Article struct {
      gorm.Model
      UserID uint
      User   User `gorm:"foreignKey:UserID"`
  }

掌握
  1. 外键在「多」的一方：articles.user_id
  2. 两端都写 foreignKey:UserID，GORM 才知道用哪一列
  3. 这就是第四章 User / Article / Todo 的关系

关键点
  - 只写切片不够，必须让外键字段存在（UserID uint）
  - Create(&User{Articles: []Article{...}}) 会级联插入文章
  - 查询关联默认不自动加载，下一课用 Preload

对照：https://gorm.io/zh_CN/docs/has_many.html
第四章：4.project/internal/model/user.go、article.go
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	gorm.Model
	Username string
	Articles []Article `gorm:"foreignKey:UserID"` // 指明外键字段为 UserID
	Todos    []Todo    `gorm:"foreignKey:UserID"`
}

type Article struct {
	gorm.Model
	UserID  uint
	Title   string
	Content string
	User    User `gorm:"foreignKey:UserID"` // Belongs To 一篇文章 → 一个用户
}

type Todo struct {
	gorm.Model
	UserID uint
	Title  string
	Done   bool
	User   User `gorm:"foreignKey:UserID"`
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}, &Article{}, &Todo{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== 级联创建：用户 + 两篇文章 + 一条待办 ========")
	u := User{
		Username: "alice",
		Articles: []Article{
			{Title: "Go 并发", Content: "goroutine"},
			{Title: "Gin 路由", Content: "Group"},
		},
		Todos: []Todo{{Title: "学关联", Done: false}},
	}
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("User.ID=%d Article0.UserID=%d Todo0.UserID=%d\n",
		u.ID, u.Articles[0].UserID, u.Todos[0].UserID)

	fmt.Println("======== 只查文章：默认不带 User ========")
	var a Article
	_ = db.First(&a, u.Articles[0].ID)
	fmt.Printf("未 Preload: Title=%s User.Username=%q（空，关联未加载）\n", a.Title, a.User.Username)

	fmt.Println("看终端 CREATE TABLE：articles.user_id / todos.user_id 就是外键列。")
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
  go run "04_关联/01_BelongsTo与HasMany.go"

预期：一张 INSERT users，再 INSERT articles/todos 并带上 user_id；First 文章时 User.Username 为空。
小练习：再 Create 一个独立 Article{UserID: u.ID, Title: "..."}，确认不必嵌在 User 里也能归属。
*/
