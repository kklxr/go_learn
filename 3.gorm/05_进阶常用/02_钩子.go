/*
本节：钩子

学什么
  在 CRUD 前后自动跑模型方法：BeforeCreate / AfterFind 等。

语法
  func (u *User) BeforeCreate(tx *gorm.DB) error {
      u.Name = strings.TrimSpace(u.Name)
      return nil
  }
  func (u *User) AfterFind(tx *gorm.DB) error { ... }

掌握
  1. 签名必须是 func(*gorm.DB) error，否则不会被调用
  2. 返回 error 会中止当前 Create/Update/Delete
  3. 用 map 创建/更新不触发钩子

关键点
  - 钩子里再用 tx.Create 同类对象容易递归，必须有退出条件
  - BeforeCreate 适合填默认值、规范化字段；鉴权不要放这里
  - SkipHooks 会话可跳过钩子（见 Session 课）

对照：https://gorm.io/zh_CN/docs/hooks.html
*/
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	ID   uint
	Name string
	Role string
}

// BeforeCreate 创建前规范化名称；空名字拒绝写入。
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.Name = strings.TrimSpace(u.Name)
	if u.Name == "" {
		return fmt.Errorf("Name 不能为空")
	}
	if u.Role == "" {
		u.Role = "user"
	}
	fmt.Println("[hook] BeforeCreate:", u.Name)
	return nil
}

// AfterFind 查询后补默认角色（演示用；生产更常见是读库默认值）。
func (u *User) AfterFind(tx *gorm.DB) error {
	if u.Role == "" {
		u.Role = "user"
	}
	fmt.Println("[hook] AfterFind:", u.Name)
	return nil
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== BeforeCreate 填默认 Role ========")
	u := User{Name: "  alice  "}
	if err := db.Create(&u).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("入库后 Name=%q Role=%s ID=%d\n", u.Name, u.Role, u.ID)

	fmt.Println("======== BeforeCreate 拦截非法数据 ========")
	if err := db.Create(&User{Name: "   "}).Error; err != nil {
		fmt.Printf("预期失败: %v\n", err)
	}

	fmt.Println("======== AfterFind ========")
	var got User
	_ = db.First(&got, u.ID)

	fmt.Println("======== map 创建不跑钩子 ========")
	if err := db.Model(&User{}).Create(map[string]interface{}{"name": "bob"}).Error; err != nil {
		log.Fatal(err)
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
  go run "05_进阶常用/02_钩子.go"

预期：alice 去空格且 Role=user；空白名失败；First 打印 AfterFind；map 创建 bob 无 BeforeCreate 日志。
小练习：再实现 BeforeUpdate，把 Name 统一成小写。
*/
