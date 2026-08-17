/*
本节：高级查询

学什么
  用 Model / Select / Order / Limit / Offset / Count / Distinct / Pluck / Scan 做列表与聚合。

语法
  q := db.Model(&User{})
  q.Count(&total)
  q.Order("id ASC").Limit(limit).Offset(offset).Find(&users)
  db.Select("id", "name").Find(&users)
  db.Distinct("name").Find(&users)
  db.Model(&User{}).Pluck("name", &names)
  db.Raw(...).Scan(&dto) // 或 Model.Select.Scan

掌握
  1. 先 Count 再 Limit/Offset，就是第四章 List 的分页
  2. Model(&T{}) 指定表，不一定立刻查出行
  3. Pluck 只抽一列；Scan 扫进任意结构体

关键点
  - Offset 分页在深页会慢，大数据量以后用游标（Gin 课已讲过）
  - Count 要在 Limit 之前，否则数的是当前页
  - 对照 4.project/internal/repository/user.go 的 List

对照：https://gorm.io/zh_CN/docs/query.html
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
	ID   uint
	Name string
	Age  int
}

// UserNameRow Scan 用的瘦 DTO，不必与表结构一一对应。
type UserNameRow struct {
	ID   uint
	Name string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&[]User{
		{Name: "alice", Age: 20},
		{Name: "bob", Age: 21},
		{Name: "carol", Age: 22},
		{Name: "dave", Age: 20},
		{Name: "erin", Age: 21},
	}).Error

	fmt.Println("======== 分页：Count + Limit + Offset（第四章 List） ========")
	limit, offset := 2, 2
	q := db.Model(&User{})
	var total int64
	// q.Count 统计总数
	if err := q.Count(&total).Error; err != nil {
		log.Fatal(err)
	}
	var page []User
	// Limit(2) → 这一页最多 2 条  
	// Offset(2) → 跳过前 2 条（alice、bob），从第 3 条开始
	if err := q.Order("id ASC").Limit(limit).Offset(offset).Find(&page).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total=%d limit=%d offset=%d 本页=%v\n", total, limit, offset, names(page))

	fmt.Println("======== Select 只查部分列 ========")
	var slim []User
	_ = db.Select("id", "name").Find(&slim)
	fmt.Printf("Select id,name 后 Age 应为 0: %+v\n", slim[0])

	fmt.Println("======== Distinct / Pluck / Scan ========")
	var ages []int
	_ = db.Model(&User{}).Distinct("age").Order("age").Pluck("age", &ages)
	fmt.Printf("Distinct age: %v\n", ages)

	var namesOnly []string
	_ = db.Model(&User{}).Order("id").Pluck("name", &namesOnly)
	fmt.Printf("Pluck name: %v\n", namesOnly)

	var rows []UserNameRow
	_ = db.Model(&User{}).Select("id", "name").Where("age = ?", 20).Scan(&rows)
	fmt.Printf("Scan DTO: %+v\n", rows)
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
  go run "03_CRUD/04_高级查询.go"

预期：total=5，offset=2 的一页是 carol/dave；Distinct age 三个值；Pluck 五个名字。
小练习：给 Count 加上 Where("age = ?", 21)，确认 total 与本页一致变化。
*/
