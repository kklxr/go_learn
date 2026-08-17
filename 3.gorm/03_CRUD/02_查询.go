/*
本节：查询

学什么
  用 First / Take / Last / Find 取记录，以及按主键查询。

语法
  db.First(&user, 1)                 // 按主键，ORDER BY id LIMIT 1
  db.First(&user, "name = ?", "alice")
  db.Take(&user)                     // LIMIT 1，不保证排序
  db.Last(&user)                     // ORDER BY id DESC LIMIT 1
  db.Find(&users)                    // 全部
  db.Find(&users, []int{1, 2, 3})    // 主键 IN

掌握
  1. First/Take/Last 找不到 → ErrRecordNotFound；Find 找不到 → 空切片、Error=nil
  2. 查询目标必须是指针（或指向切片的指针）
  3. First 会 ORDER BY 主键，适合「取确定的一条」

关键点
  - 第四章 GetByID 用 First，并把 ErrRecordNotFound 转成 (nil, nil)
  - db.First(&user) 不带条件时取主键最小的一条，生产上通常要带 Where
  - Find(&user) 把多行扫进单个结构体只保留最后一行，列表请用切片

对照：https://gorm.io/zh_CN/docs/query.html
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
	ID   uint
	Name string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&[]User{{Name: "alice"}, {Name: "bob"}, {Name: "carol"}}).Error

	fmt.Println("======== First 按主键 ========")
	var u User
	if err := db.First(&u, 1).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("First(1): %+v\n", u)

	fmt.Println("======== First 带条件 ========")
	var byName User
	if err := db.First(&byName, "name = ?", "bob").Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("First name=bob: %+v\n", byName)

	fmt.Println("======== Find 列表 ========")
	var all []User
	if err := db.Find(&all).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Find 全部: %d 条\n", len(all))

	fmt.Println("======== Find 主键 IN ========")
	var some []User
	if err := db.Find(&some, []int{1, 3}).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Find 1,3: %v\n", names(some))

	fmt.Println("======== 找不到 ========")
	err := db.First(&User{}, 999).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("First(999): ErrRecordNotFound")
	}
	var empty []User
	if err := db.Find(&empty, "name = ?", "nobody").Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Find nobody: len=%d err=nil（【关键】Find 找不到不是错误）\n", len(empty))
}

func names(users []User) []string {
	out := make([]string, 0, len(users))
	for _, u := range users {
		out = append(out, u.Name)
	}
	return out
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
  go run "03_CRUD/02_查询.go"

预期：First 打出 alice/bob；Find 3 条；Find(1,3) 两条；First(999) 报 RecordNotFound；Find nobody 长度为 0。
小练习：把 First 改成 Take，观察 SQL 是否还带 ORDER BY。
*/
