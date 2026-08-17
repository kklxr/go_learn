/*
本节：泛型 API 简介

学什么
  认识 GORM v1.30+ 的 gorm.G[T]，能读官网示例即可；第四章仍用传统 API。

语法
  ctx := context.Background()
  err := gorm.G[User](db).Create(ctx, &user)
  user, err := gorm.G[User](db).Where("id = ?", 1).First(ctx)
  users, err := gorm.G[User](db).Where("name = ?", "alice").Find(ctx)
  err = gorm.G[User](db).Where("id = ?", id).Update(ctx, "Name", "bob")
  err = gorm.G[User](db).Where("id = ?", id).Delete(ctx)

掌握
  1. 泛型 API 把结果类型写进 G[T]，少传 &user
  2. 每个操作都带 context.Context
  3. 本仓库 4.project 用传统 API（db.Create / db.First），先精通那套

关键点
  - 两套 API 可以共用同一个 *gorm.DB
  - 官网首页现在默认展示泛型写法，对照传统 API 时别混方法链
  - 关联、钩子、Session 仍以传统文档为主，不必强行全换

对照：https://gorm.io/zh_CN/docs/the_generics_way.html
*/
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	gorm.Model
	Name string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	fmt.Println("======== 泛型 Create / First / Find ========")
	u := User{Name: "alice"}
	if err := gorm.G[User](db).Create(ctx, &u); err != nil {
		log.Fatal(err)
	}

	got, err := gorm.G[User](db).Where("id = ?", u.ID).First(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("First: ID=%d Name=%s\n", got.ID, got.Name)

	list, err := gorm.G[User](db).Where("name = ?", "alice").Find(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Find: %d 条\n", len(list))

	fmt.Println("======== 对照：同一件事的传统 API ========")
	var legacy User
	_ = db.First(&legacy, u.ID)
	fmt.Printf("传统 First: %+v（第四章用这种）\n", legacy.Name)

	fmt.Println("学完本课即可进入 4.project；CRUD 请用传统 API 读 repository。")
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
  go run "06_对照项目/02_泛型API简介.go"

预期：泛型 Create/First/Find 成功；再打印传统 First 的 alice。
小练习：用 gorm.G[User](db).Where("id = ?", u.ID).Update(ctx, "Name", "bob") 改名。
*/
