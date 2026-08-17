/*
本节：Has One 与 Many To Many

学什么
  一对一（User has one Profile）和多对多（Article many2many Tag）及中间表约定。

语法
  type User struct {
      Profile Profile `gorm:"foreignKey:UserID"`
  }
  type Profile struct {
      UserID uint
  }
  type Article struct {
      Tags []Tag `gorm:"many2many:article_tags"`
  }

掌握
  1. Has One 外键仍在「从属」方（profiles.user_id），与 Has Many 相同，只是基数为 1
  2. many2many 会多一张中间表，默认名由双方表名拼出，可用标签指定
  3. 中间表存两列外键，一般不直接当业务表改

关键点
  - 不要把 Has One 写成切片；不要把 Has Many 写成单个结构体
  - 中间表名 article_tags 对齐官网习惯；GORM 会 AutoMigrate 建出这张表
  - 删除中间表关系 ≠ 删除 Tag 本身（见 04_关联模式）

对照：https://gorm.io/zh_CN/docs/has_one.html
https://gorm.io/zh_CN/docs/many_to_many.html
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 一对一，一个用户有一个资料，一份资料只属于一个用户
type User struct {
	gorm.Model
	Username string
	Profile  Profile `gorm:"foreignKey:UserID"` // Has One
}

type Profile struct {
	gorm.Model
	UserID uint
	Bio    string
}

// 多对多，一篇文章可以有多个标签，一个标签可以有多篇文章
type Article struct {
	gorm.Model
	Title string
	Tags  []Tag `gorm:"many2many:article_tags"`
}

type Tag struct {
	gorm.Model
	Name     string
	Articles []Article `gorm:"many2many:article_tags"`
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}, &Profile{}, &Article{}, &Tag{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== Has One：用户 + 资料 ========")
	u := User{Username: "alice", Profile: Profile{Bio: "Go learner"}}
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Profile.UserID=%d Bio=%s\n", u.Profile.UserID, u.Profile.Bio)

	fmt.Println("======== Many2Many：文章打两个标签 ========")
	a := Article{
		Title: "GORM 关联",
		Tags:  []Tag{{Name: "go"}, {Name: "orm"}},
	}
	if err := db.Create(&a).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Article.ID=%d TagIDs=%d,%d（看终端 INSERT INTO article_tags）\n",
		a.ID, a.Tags[0].ID, a.Tags[1].ID)

	var count int64
	_ = db.Table("article_tags").Count(&count)
	fmt.Printf("中间表 article_tags 行数=%d（预期 2）\n", count)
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
  go run "04_关联/02_HasOne与Many2Many.go"

预期：CREATE TABLE 含 profiles、article_tags；创建文章后中间表 2 行。
小练习：给第二篇文章复用已有 Tag（先查出 go 标签再放进 Tags），观察中间表是否只增行、不重复插 tags。
*/
