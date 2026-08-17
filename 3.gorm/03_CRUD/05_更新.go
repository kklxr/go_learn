/*
本节：更新

学什么
  区分 Update / Updates / Save；搞清 struct 零值不会被 Updates。

语法
  db.Model(&user).Update("Name", "bob")                 // 单列，零值也会写
  db.Model(&user).Updates(User{Name: "bob"})            // struct：跳过零值
  db.Model(&user).Updates(map[string]interface{}{"name": "", "age": 0})
  db.Save(&user)                                        // 全字段（有主键则 UPDATE）

掌握
  1. Updates(struct) 不更新 0 / false / ""
  2. 要更新零值：用 map、Update 单列，或 Select 指定列
  3. Save 保存所有字段，误用会把其它列覆盖成零值

关键点
  - 【易错】把 Done 改回 false 必须用 map 或 Update("done", false)
  - 第四章 Update 用的是 Save（先 First 再改字段再 Save，内存里是完整对象）
  - 没有 Model / Where 的 Updates 可能变成全表更新，务必带条件

对照：https://gorm.io/zh_CN/docs/update.html
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Todo struct {
	ID    uint
	Title string
	Done  bool
	Count int
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&Todo{}); err != nil {
		log.Fatal(err)
	}
	t := Todo{Title: "学更新", Done: true, Count: 3}
	_ = db.Create(&t).Error

	fmt.Println("======== Update 单列（可写零值） ========")
	if err := db.Model(&t).Update("Count", 0).Error; err != nil {
		log.Fatal(err)
	}
	reload(db, t.ID, "Update Count=0")

	fmt.Println("======== Updates(struct) 跳过零值 ========")
	if err := db.Model(&t).Updates(Todo{Title: "已改标题", Done: false, Count: 0}).Error; err != nil {
		log.Fatal(err)
	}
	reload(db, t.ID, "Updates(struct) 后：Title 应变，Done/Count 通常仍是旧值")

	fmt.Println("======== Updates(map) 可写零值 ========")
	if err := db.Model(&t).Updates(map[string]interface{}{"done": false, "count": 0}).Error; err != nil {
		log.Fatal(err)
	}
	reload(db, t.ID, "Updates(map) 后")

	fmt.Println("======== Save 全字段 ========")
	var full Todo
	_ = db.First(&full, t.ID)
	full.Title = "Save 写法"
	if err := db.Save(&full).Error; err != nil {
		log.Fatal(err)
	}
	reload(db, t.ID, "Save 后")
}

func reload(db *gorm.DB, id uint, tag string) {
	var t Todo
	_ = db.First(&t, id)
	fmt.Printf("%s → Title=%s Done=%v Count=%d\n", tag, t.Title, t.Done, t.Count)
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
  go run "03_CRUD/05_更新.go"

预期：Update Count=0 生效；Updates(struct) 改标题但不把 Done 打成 false；map 能把 Done/Count 写成零值。
小练习：试 db.Model(&Todo{}).Updates(...) 不带 Where，看 SQL 是否变成全表更新（教学库随意，生产禁止）。
*/
