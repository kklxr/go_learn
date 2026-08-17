/*
本节：删除

学什么
  默认软删除、Unscoped 物理删除、按条件批量删除。

语法
  db.Delete(&user)
  db.Delete(&User{}, id)
  db.Where("name = ?", "alice").Delete(&User{})
  db.Unscoped().Delete(&user)     // 物理 DELETE
  db.Unscoped().Find(&users)      // 含已软删

掌握
  1. 模型含 gorm.DeletedAt（或嵌入 gorm.Model/Base）时 Delete = UPDATE deleted_at
  2. 普通查询自动过滤已软删；恢复或审计用 Unscoped
  3. 批量删必须带条件，避免删整张表

关键点
  - 【易错】Delete(&User{}) 无主键、无 Where 时，GORM 会报错或拒绝全表删除（版本行为以终端为准）
  - 软删后唯一索引仍占用：已删 alice 会挡住再注册 alice
  - 第四章 repository.Delete 就是软删

对照：https://gorm.io/zh_CN/docs/delete.html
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
	gorm.Model
	Name string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&[]User{{Name: "alice"}, {Name: "bob"}, {Name: "carol"}}).Error

	fmt.Println("======== 按主键软删 ========")
	if err := db.Delete(&User{}, 1).Error; err != nil {
		log.Fatal(err)
	}
	err := db.First(&User{}, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("alice 普通查询：不存在")
	}

	fmt.Println("======== 软删后表里还在 ========")
	var withDeleted []User
	_ = db.Unscoped().Find(&withDeleted)
	fmt.Printf("Unscoped Find 共 %d 条（含已删）\n", len(withDeleted))

	var alive []User
	_ = db.Find(&alive)
	fmt.Printf("普通 Find 共 %d 条\n", len(alive))

	fmt.Println("======== 按条件批量软删 ========")
	if err := db.Where("name = ?", "bob").Delete(&User{}).Error; err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== 物理删除 carol ========")
	if err := db.Unscoped().Where("name = ?", "carol").Delete(&User{}).Error; err != nil {
		log.Fatal(err)
	}
	var leftover []User
	_ = db.Unscoped().Find(&leftover)
	fmt.Printf("物理删 carol 后 Unscoped 剩余 %d 条（alice/bob 仍在，只是软删）\n", len(leftover))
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
  go run "03_CRUD/06_删除.go"

预期：删 alice 的 SQL 是 UPDATE deleted_at；普通 Find 变少；Unscoped 仍能看到；carol 的 SQL 是 DELETE。
小练习：软删后再 Create Name=alice，若加上 uniqueIndex 观察是否冲突。
*/
