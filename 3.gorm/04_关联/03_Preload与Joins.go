/*
本节：Preload 与 Joins

学什么
  用 Preload 预加载关联，避免 N+1；用 Joins 按关联条件过滤。

语法
  db.Preload("User").First(&article, id)
  db.Preload("Articles").First(&user, id)
  db.Preload("Articles", "title LIKE ?", "%Go%").First(&user, id)
  db.Joins("JOIN users ON users.id = articles.user_id").Where("users.username = ?", "alice")

掌握
  1. 默认查询不带关联；Preload 会再发一条（或几条）IN 查询
  2. 循环里 First 关联 = N+1；列表请 Preload
  3. Joins 把关联表连进同一条 SQL，适合 WHERE 关联字段

关键点
  - Preload 字段名是结构体字段名（"User"），不是表名 users
  - 第四章 GetByID / List 都 Preload("User")
  - Joins("User") 的 SQL 别名是字段名 User，WHERE 写 users.xxx 会在 SQLite 上报错；显式 JOIN 更稳

对照：https://gorm.io/zh_CN/docs/preload.html
第四章：4.project/internal/repository/article.go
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
	Articles []Article `gorm:"foreignKey:UserID"`
}

type Article struct {
	gorm.Model
	UserID  uint
	Title   string
	Content string
	User    User `gorm:"foreignKey:UserID"`
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}, &Article{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&User{
		Username: "alice",
		Articles: []Article{
			{Title: "Go 并发", Content: "goroutine"},
			{Title: "Gin 路由", Content: "Group"},
		},
	}).Error
	_ = db.Create(&User{
		Username: "bob",
		Articles: []Article{{Title: "SQL 基础", Content: "SELECT"}},
	}).Error

	fmt.Println("======== 【易错】不 Preload：N+1 雏形 ========")
	var articles []Article
	_ = db.Find(&articles)
	for i := range articles {
		// 每篇文章再查一次用户——列表一长就是 N+1。
		_ = db.First(&articles[i].User, articles[i].UserID)
	}
	fmt.Printf("循环内 First User，共 %d 篇文章（看终端有多少条 SELECT users）\n", len(articles))

	fmt.Println("======== Preload：两条 SQL 搞定列表 ========")
	var withUser []Article
	if err := db.Order("id").Find(&withUser).Preload("User").Error; err != nil {
		log.Fatal(err)
	}
	for _, a := range withUser {
		fmt.Printf("  article=%s author=%s\n", a.Title, a.User.Username)
	}

	fmt.Println("======== Preload 反向：用户带文章 ========")
	var alice User
	_ = db.Preload("Articles").Where("username = ?", "alice").First(&alice)
	fmt.Printf("alice 的文章数=%d\n", len(alice.Articles))

	fmt.Println("======== Joins：按作者名过滤文章 ========")
	var aliceArticles []Article
	// 【关键】显式 JOIN 写出表名，避免 Joins("User") 别名 User 与 users.username 对不上。
	if err := db.Joins("JOIN users ON users.id = articles.user_id AND users.deleted_at IS NULL").
		Where("users.username = ?", "alice").
		Find(&aliceArticles).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Joins 过滤 alice 的文章数=%d\n", len(aliceArticles))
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
  go run "04_关联/03_Preload与Joins.go"

预期：第一段对每篇文章 SELECT users；Preload 段是 SELECT articles 再 SELECT users WHERE id IN (...)。
小练习：给 Preload("Articles") 加条件，只加载 Title LIKE %Go% 的文章。
*/
