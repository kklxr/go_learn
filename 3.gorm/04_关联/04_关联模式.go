/*
本节：关联模式

学什么
  用 Association 增删改「关系」，多数操作不删除关联记录本身。

语法
  db.Model(&user).Association("Articles").Find(&articles)
  db.Model(&user).Association("Articles").Append(&article)
  db.Model(&user).Association("Articles").Replace(&article)
  db.Model(&user).Association("Articles").Delete(&article)
  db.Model(&user).Association("Articles").Clear()
  db.Model(&user).Association("Articles").Count()

掌握
  1. Association 操作的是外键或中间表，默认不是 DELETE 文章行
  2. Append 添加关系；Replace 覆盖为给定集合；Clear 清空关系
  3. Delete 在 Has Many 上通常把外键置空（或删中间表行）

关键点
  - 源对象必须带主键（先 First 出 user）
  - 字段名用结构体字段 "Articles"，不是表名
  - 真要连记录一起删：db.Select("Articles").Delete(&user) 或自己删

对照：https://gorm.io/zh_CN/docs/associations.html#Association-Mode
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
	UserID uint
	Title  string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}, &Article{}); err != nil {
		log.Fatal(err)
	}

	u := User{Username: "alice"}
	_ = db.Create(&u).Error
	a1 := Article{Title: "第一篇"}
	a2 := Article{Title: "第二篇"}
	a3 := Article{Title: "第三篇"}
	_ = db.Create(&[]Article{a1, a2, a3}).Error
	// Create 切片会回填 ID
	a1, a2, a3 = mustReload(db, "第一篇"), mustReload(db, "第二篇"), mustReload(db, "第三篇")

	assoc := db.Model(&u).Association("Articles")

	fmt.Println("======== Append 建立关系 ========")
	if err := assoc.Append(&a1, &a2); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Count=%d\n", assoc.Count())

	fmt.Println("======== Replace 只保留第三篇 ========")
	if err := db.Model(&u).Association("Articles").Replace(&a3); err != nil {
		log.Fatal(err)
	}
	printTitles(db, u, "Replace 后")

	fmt.Println("======== Delete 解除第三篇关系（文章行还在） ========")
	if err := db.Model(&u).Association("Articles").Delete(&a3); err != nil {
		log.Fatal(err)
	}
	var still Article
	_ = db.First(&still, a3.ID)
	fmt.Printf("文章仍在: ID=%d Title=%s UserID=%d（Has Many 下外键常被置 0）\n", still.ID, still.Title, still.UserID)

	fmt.Println("======== Clear 清空 ========")
	_ = db.Model(&u).Association("Articles").Append(&a1)
	if err := db.Model(&u).Association("Articles").Clear(); err != nil {
		log.Fatal(err)
	}
	printTitles(db, u, "Clear 后")
	var total int64
	_ = db.Model(&Article{}).Count(&total)
	fmt.Printf("articles 表仍有 %d 行（关系没了，记录还在）\n", total)
}

func mustReload(db *gorm.DB, title string) Article {
	var a Article
	if err := db.First(&a, "title = ?", title).Error; err != nil {
		log.Fatal(err)
	}
	return a
}

func printTitles(db *gorm.DB, u User, tag string) {
	var articles []Article
	_ = db.Model(&u).Association("Articles").Find(&articles)
	titles := make([]string, 0, len(articles))
	for _, a := range articles {
		titles = append(titles, a.Title)
	}
	fmt.Printf("%s: %v\n", tag, titles)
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
  go run "04_关联/04_关联模式.go"

预期：Append 后 Count=2；Replace 只剩第三篇；Delete/Clear 后文章行数仍为 3。
小练习：对 Many2Many 的 Tags 做一次 Clear，确认只删中间表、不删 tags 行。
*/
