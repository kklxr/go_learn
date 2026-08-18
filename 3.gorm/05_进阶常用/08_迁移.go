/*
本节：迁移

学什么
  AutoMigrate = 自动建表、新增字段、新增索引
	但是它不会删除字段、不会修改已有字段类型、不会重命名字段，只能做安全的增量变更。

语法
  db.AutoMigrate(&User{}, &Article{}, &Todo{})
  db.Migrator().HasTable(&User{})
  db.Migrator().HasColumn(&User{}, "Email")

掌握
  1. 学习项目 / 第一阶段用 AutoMigrate 最快
  2. 不会删除旧列、不会重命名列、不会改列类型（多数情况）
  3. 第四章同时提供 migrations/001_init.sql 供对照 database/sql

关键点
  - 「删字段」只改结构体再 AutoMigrate，数据库里列还在
  - 唯一索引、外键在 SQLite 与 MySQL 上表现不完全一样
  - 生产推荐 goose / golang-migrate 管理 SQL 版本

对照：https://gorm.io/zh_CN/docs/migration.html
第四章：4.project/internal/database/database.go、migrations/001_init.sql
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type UserV1 struct {
	ID   uint
	Name string
}

func (UserV1) TableName() string { return "users" }

type UserV2 struct {
	ID    uint
	Name  string
	Email string `gorm:"size:128"`
}

func (UserV2) TableName() string { return "users" }

func main() {
	db := mustOpen()

	fmt.Println("======== 第一次 AutoMigrate：建表 ========")
	if err := db.AutoMigrate(&UserV1{}); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("HasTable users=%v HasColumn email=%v\n",
		db.Migrator().HasTable(&UserV1{}),
		db.Migrator().HasColumn(&UserV1{}, "Email"))

	fmt.Println("======== 第二次：补列 Email ========")
	if err := db.AutoMigrate(&UserV2{}); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("HasColumn email=%v\n", db.Migrator().HasColumn(&UserV2{}, "Email"))

	fmt.Println("AutoMigrate 等价心智见 4.project/migrations/001_init.sql：")
	fmt.Println("  CREATE TABLE / INDEX / FOREIGN KEY 可以对照阅读。")
	fmt.Println("它不会：DROP COLUMN、RENAME COLUMN、做数据回填。")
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
  go run "05_进阶常用/08_迁移.go"

预期：第一次 CREATE TABLE 无 email；第二次 ALTER/补列后 HasColumn email=true。
小练习：打开 4.project/migrations/001_init.sql，对照 User/Article/Todo 的 GORM 标签。
*/
