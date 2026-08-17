/*
本节：原生 SQL

学什么
  用 Raw / Exec / Scan 执行 SQL；知道什么时候不该硬用 ORM。

语法
  db.Raw("SELECT id, name FROM users WHERE id = ?", 1).Scan(&user)
  db.Exec("UPDATE users SET name = ? WHERE id = ?", "bob", 1)
  db.Raw("SELECT COUNT(*) FROM users").Scan(&count)

掌握
  1. 永远用 ? 占位，禁止字符串拼接用户输入
  2. Raw 用于查询，Exec 用于写；结果用 Scan 进结构体或变量
  3. 复杂报表、窗口函数、数据库方言特性适合 Raw

关键点
  - 能用 Where/Select 表达的简单 CRUD，优先 ORM，便于换库和钩子
  - Scan 列名对齐结构体的 column 约定（snake_case）
  - Exec 的 RowsAffected 在 result 上：db.Exec(...).RowsAffected

对照：https://gorm.io/zh_CN/docs/sql_builder.html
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

type NameAge struct {
	Name string
	Age  int
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&[]User{{Name: "alice", Age: 20}, {Name: "bob", Age: 21}}).Error

	fmt.Println("======== Raw + Scan 单行 ========")
	var u User
	if err := db.Raw("SELECT id, name, age FROM users WHERE name = ?", "alice").Scan(&u).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Raw alice: %+v\n", u)

	fmt.Println("======== Raw + Scan 列表 / 聚合 ========")
	var rows []NameAge
	_ = db.Raw("SELECT name, age FROM users WHERE age >= ? ORDER BY id", 20).Scan(&rows)
	fmt.Printf("列表: %+v\n", rows)

	var count int64
	_ = db.Raw("SELECT COUNT(*) FROM users").Scan(&count)
	fmt.Printf("COUNT=%d\n", count)

	fmt.Println("======== Exec 写操作 ========")
	result := db.Exec("UPDATE users SET age = ? WHERE name = ?", 30, "bob")
	if result.Error != nil {
		log.Fatal(result.Error)
	}
	fmt.Printf("UPDATE RowsAffected=%d\n", result.RowsAffected)

	fmt.Println("【易错】不要写: fmt.Sprintf(\"WHERE name = '%s'\", input) —— 这是 SQL 注入。")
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
  go run "05_进阶常用/05_原生SQL.go"

预期：Scan 出 alice；COUNT=2；UPDATE RowsAffected=1。
小练习：用 Exec 插入一行 carol，再用 Raw 查出来。
*/
