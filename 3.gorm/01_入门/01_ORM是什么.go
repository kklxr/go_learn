/*
本节：ORM 是什么

学什么
  理解 GORM 把 Go 结构体映射成数据库表，CRUD 方法对应 SQL。

语法
  type User struct { ID uint; Name string }
  db.AutoMigrate(&User{})          // ≈ CREATE TABLE users
  db.Create(&User{Name: "alice"})  // ≈ INSERT
  db.First(&user, 1)               // ≈ SELECT ... LIMIT 1
  db.Find(&users)                  // ≈ SELECT ...
  db.Model(&user).Update("Name", "bob") // ≈ UPDATE
  db.Delete(&user)                 // ≈ DELETE（有 DeletedAt 则是软删）

掌握
  1. ORM = Object-Relational Mapping：结构体字段 ↔ 表列
  2. 日常 CRUD 用 GORM；复杂报表、批量运维仍可写 SQL（见 05_原生SQL）
  3. 终端打印的 SQL 才是真相，结构体只是生成 SQL 的输入

关键点
  - GORM 不是另一种 SQL 方言，底层仍走 database/sql
  - 第四章 repository 里每一行 GORM 调用都能在终端找到对应 SQL

对照：https://gorm.io/zh_CN/docs/
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// User 演示用模型：一个结构体对应一张表。
// 【关键】未写 gorm 标签时，GORM 按约定：表名 users、列名 id/name。
type User struct {
	ID   uint
	Name string
}

func main() {
	// 【关键】教学用内存 SQLite：零依赖、每次运行都是空库。
	// cache=shared 让同进程连接看到同一块内存；再把连接数设为 1，避免连接池各自一份空库。
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 把生成的 SQL 打到终端
	})
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)

	// 按结构体建表。看终端：CREATE TABLE `users` ...
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== 1. Create ≈ INSERT ========")
	u := User{Name: "alice"}
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}
	// 【关键】Create 成功后会把自增主键回填到 u.ID。
	fmt.Printf("回填后的结构体: %+v\n", u)

	fmt.Println("======== 2. First ≈ SELECT ... LIMIT 1 ========")
	var got User
	if err := db.First(&got, u.ID).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("查到: %+v\n", got)

	fmt.Println("======== 3. 等价心智（不必手写，但必须能读） ========")
	fmt.Println("  CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT);")
	fmt.Println("  INSERT INTO users (name) VALUES ('alice');")
	fmt.Println("  SELECT * FROM users WHERE id = 1 LIMIT 1;")
	fmt.Println("GORM 只是帮你生成这些 SQL，并扫描回结构体。")
}

/*
运行：
  cd 3.gorm
  go run "01_入门/01_ORM是什么.go"

预期：终端出现 CREATE TABLE / INSERT / SELECT；打印回填后的 ID 和 Name=alice。
常见失败：本目录有多个 main，不要 go run .。
小练习：再 Create 一个 Name=bob 的用户，用 db.Find(&[]User{}) 列出全部，对照终端 SELECT。
*/
