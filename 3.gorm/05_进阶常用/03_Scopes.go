/*
本节：Scopes

学什么
  把常用查询条件抽成函数，用 db.Scopes 组合复用。

语法
  func Paginate(limit, offset int) func(db *gorm.DB) *gorm.DB {
      return func(db *gorm.DB) *gorm.DB {
          return db.Limit(limit).Offset(offset)
      }
  }
  db.Scopes(Paginate(20, 0), Published).Find(&articles)

掌握
  1. Scope 签名：func(*gorm.DB) *gorm.DB，可再包一层闭包吃参数
  2. 多个 Scopes 按参数顺序叠加
  3. 分页、未删除、按用户过滤都适合抽 Scope

关键点
  - 第四章 List 里的 Limit/Offset 可以直接收成 Paginate
  - Scope 里不要忘记 return db
  - 与钩子不同：Scope 是调用方显式选择的，不是隐式触发

对照：https://gorm.io/zh_CN/docs/scopes.html
*/

/*
Scope 本质：封装可复用查询片段，可以自由组合
两种写法：无参 scope、带参数 scope（外层闭包接收参数）
签名标准：func(db *gorm.DB) *gorm.DB
.Scopes(s1,s2,s3) 多个条件依次叠加
Scope 必须手动调用，不会自动生效，和钩子完全不一样
scope 里面必须 return db
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Article struct {
	ID        uint
	UserID    uint
	Title     string
	Published bool
}

func Paginate(limit, offset int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if limit <= 0 {
			limit = 20
		}
		if offset < 0 {
			offset = 0
		}
		return db.Limit(limit).Offset(offset)
	}
}

func Published(db *gorm.DB) *gorm.DB {
	return db.Where("published = ?", true)
}

func ByUser(userID uint) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("user_id = ?", userID)
	}
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&Article{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&[]Article{
		{UserID: 1, Title: "A1", Published: true},
		{UserID: 1, Title: "A2", Published: false},
		{UserID: 1, Title: "A3", Published: true},
		{UserID: 2, Title: "B1", Published: true},
	}).Error

	var list []Article
	if err := db.Model(&Article{}).
		Scopes(ByUser(1), Published, Paginate(10, 0)).
		Order("id").
		Find(&list).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("user=1 且已发布: %d 条 →", len(list))
	for _, a := range list {
		fmt.Printf(" %s", a.Title)
	}
	fmt.Println()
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
  go run "05_进阶常用/03_Scopes.go"

预期：命中 A1、A3 两条；SQL 含 user_id、published、LIMIT。
小练习：给 Paginate 传入 limit=1 offset=1，只留下 A3。
*/
