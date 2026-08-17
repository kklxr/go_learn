/*
本节：模型定义与约定

学什么
  GORM 如何把结构体名/字段名映射成表名/列名，以及默认主键约定。

语法
  type User struct {
      ID   uint   // 默认主键
      Name string // 列名 name
  }
  // 表名约定：User → users（snake_case + 复数）
  db.AutoMigrate(&User{})

掌握
  1. 主键默认字段名 ID（任意数字类型）
  2. 表名：结构体名转 snake_case 再复数；列名：字段名转 snake_case
  3. 未导出字段（小写开头）不会映射到数据库

关键点
  - GormUserName → 表 gorm_user_names，字段 CreatedAt → created_at
  - 可用 TableName() 或 column 标签覆盖约定，先熟悉默认再覆盖
  - AutoMigrate 按当前结构体补表/补列，不会删列（见 05_进阶常用/08_迁移）

对照：https://gorm.io/zh_CN/docs/models.html
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// User 遵循 GORM 默认约定，无需任何标签也能工作。
type User struct {
	ID        uint   // 【关键】名为 ID 即默认主键、自增
	Name      string // 列名 name
	MemberAge int    // 【关键】MemberAge → member_age
	ignored   string // 【易错】未导出字段不建列、不读写
}

func main() {
	db := mustOpen()
	// AutoMigrate 按当前结构体补表/补列，不会删列（见 05_进阶常用/08_迁移）
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}

	u := User{Name: "alice", MemberAge: 20, ignored: "不会入库"}
	// Create 插入一条记录，返回 error
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}

	var got User
	// 按主键取一条记录，返回 error
	if err := db.First(&got, u.ID).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("读回: ID=%d Name=%s MemberAge=%d ignored=%q（应为空串）\n",
		got.ID, got.Name, got.MemberAge, got.ignored)

	fmt.Println("约定对照：")
	fmt.Println("  结构体 User      → 表 users")
	fmt.Println("  字段 ID          → 列 id 主键")
	fmt.Println("  字段 MemberAge   → 列 member_age")
	fmt.Println("  字段 ignored     → 无列")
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
  go run "02_模型/01_模型定义与约定.go"

预期：CREATE TABLE 里能看到 id / name / member_age，没有 ignored；读回 ignored 为空。
小练习：给 User 加 TableName() string { return "app_users" }，观察 SQL 里的表名变化。
*/
