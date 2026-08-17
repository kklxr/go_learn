/*
本节：字段标签

学什么
  用 gorm:"..." 覆盖列名、类型、长度、空值、索引，以及忽略字段。

语法
  Username string `gorm:"size:64;not null;uniqueIndex"`
  Content  string `gorm:"type:text;not null"`
  UserID   uint   `gorm:"not null;index"`
  Secret   string `gorm:"-"`                 // 读写都忽略
  Internal string `gorm:"-:migration"`       // 迁移忽略，代码仍可读

掌握
  1. 多个标签用分号 ; 分隔，大小写不敏感，习惯 camelCase
  2. 第四章 User/Article/Todo 的标签都能在本课找到对应项
  3. "-" 与 json:"-" 是两套标签，各管各的

关键点
  - uniqueIndex 建唯一索引；index 建普通索引；同名 index 标签组成联合索引
  - type 建议写通用类型（string/text/int）；写死 MEDIUMINT 会绑死某种数据库
  - 指针字段 *string 才能表示 SQL NULL；string 零值是 "" 不是 NULL

对照：https://gorm.io/zh_CN/docs/models.html#字段标签
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// User 标签写法对齐 4.project/internal/model/user.go 的常用项。
type User struct {
	//primaryKey 主键
	ID       uint   `gorm:"primaryKey"`
	//size:64 长度为64 ;not null不能空 ;uniqueIndex唯一索引
	Username string `gorm:"size:64;not null;uniqueIndex"` 
	Email    string `gorm:"size:128;not null;uniqueIndex"`
	//用长文本，不要短 VARCHAR
	Bio      string `gorm:"type:text"`
	Secret   string `gorm:"-"` // 【关键】不会出现在 INSERT/SELECT 里
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}

	u := User{Username: "alice", Email: "alice@example.com", Bio: "hi", Secret: "不入库"}
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}

	var got User
	if err := db.First(&got, u.ID).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("读回 Username=%s Email=%s Bio=%s Secret=%q（应为空）\n",
		got.Username, got.Email, got.Bio, got.Secret)

	// 【易错】uniqueIndex 冲突：再插相同 username 会失败。
	dup := User{Username: "alice", Email: "other@example.com"}
	if err := db.Create(&dup).Error; err != nil {
		fmt.Printf("重复 username 失败（预期）: %v\n", err)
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
  go run "02_模型/03_字段标签.go"

预期：CREATE TABLE 含 UNIQUE 索引；Secret 不出现在 INSERT；第二次 Create alice 报错。
小练习：给 Bio 加上 not null，不赋值再 Create，观察是否失败。
*/
