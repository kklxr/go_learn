/*
本节：gorm.Model 与软删除

学什么
  嵌入 gorm.Model 自动获得 ID、CreatedAt、UpdatedAt、DeletedAt；Delete 默认软删。

语法
  type User struct {
      gorm.Model           // 展开为 ID + CreatedAt + UpdatedAt + DeletedAt
      Name string
  }
  db.Delete(&user)         // UPDATE users SET deleted_at = now
  db.First(&user, id)      // 自动加 WHERE deleted_at IS NULL
  db.Unscoped().Delete(&user) // 真正 DELETE FROM

掌握
  1. gorm.Model 是官方预制的嵌入结构体，不是必须用，第四章用自定义 Base
  2. 只要有 gorm.DeletedAt 字段，Delete 就是软删
  3. 查询默认过滤已软删行；要包含已删必须 Unscoped()

关键点
  - 软删后 First 返回 ErrRecordNotFound，行还在表里
  - uniqueIndex 与软删组合时，「已删用户名」仍占唯一键，这是生产常见坑
  - json:"-" 常打在 DeletedAt 上，避免把删除标记吐给前端（第四章 Base 就是这样）

对照：https://gorm.io/zh_CN/docs/delete.html#软删除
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

// User 嵌入官方 gorm.Model。
type User struct {
	gorm.Model
	Name string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}

	u := User{Name: "alice"}
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("创建后: ID=%d CreatedAt=%s\n", u.ID, u.CreatedAt.Format("15:04:05"))

	fmt.Println("======== 软删除 ========")
	// Delete 软删并不是真正删除，而是设置 DeletedAt 字段
	if err := db.Delete(&u).Error; err != nil {
		log.Fatal(err)
	}

	var got User
	err := db.First(&got, u.ID).Error
	// 【关键】软删后普通查询视为不存在。
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("普通 First：记录不存在（已被软删过滤）")
	}

	var includingDeleted User
	// Unscoped 查询包含已删行
	if err := db.Unscoped().First(&includingDeleted, u.ID).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Unscoped First：仍在表里, DeletedAt=%v\n", includingDeleted.DeletedAt.Time)

	fmt.Println("======== 物理删除 ========")
	// Unscoped 后再 Delete 才真正删除
	if err := db.Unscoped().Delete(&User{}, u.ID).Error; err != nil {
		log.Fatal(err)
	}
	err = db.Unscoped().First(&User{}, u.ID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("Unscoped 后再查：行已真正删除")
	}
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
  go run "02_模型/02_gormModel与软删除.go"

预期：Delete 对应 UPDATE deleted_at；随后 First 报 RecordNotFound；Unscoped 能读到；再 Unscoped Delete 后彻底没有。
小练习：软删后再 Create 同名用户，想一想若 Name 有 uniqueIndex 会不会冲突（下一课标签课可验证）。
*/
