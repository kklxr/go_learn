/*
本节：事务

学什么
  用 db.Transaction(fn) 把多步写入包成原子操作；出错自动回滚。

语法
  err := db.Transaction(func(tx *gorm.DB) error {
      if err := tx.Create(&user).Error; err != nil {
          return err // 返回非 nil → 回滚
      }
      return nil     // nil → 提交
  })
  tx := db.Begin()
  tx.Commit() / tx.Rollback()

掌握
  1. 推荐闭包 Transaction：少漏 Commit/Rollback
  2. 闭包里必须用 tx，不能再用外层 db，否则不在同一事务
  3. panic 也会回滚

关键点
  - 转账、下单+扣库存、创建用户+资料 这类「要么全成要么全不成」才用事务
  - 嵌套 Transaction 默认 SavePoint；本课先掌握一层
  - 手动 Begin 必须 defer 处理 Rollback，生产更易漏

对照：https://gorm.io/zh_CN/docs/transactions.html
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
	ID    uint
	Name  string
	Email string `gorm:"uniqueIndex"`
}

type Profile struct {
	ID     uint
	UserID uint
	Bio    string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}, &Profile{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== 成功提交 ========")
	err := db.Transaction(func(tx *gorm.DB) error {
		u := User{Name: "alice", Email: "alice@example.com"}
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		return tx.Create(&Profile{UserID: u.ID, Bio: "ok"}).Error
	})
	if err != nil {
		log.Fatal(err)
	}
	var n int64
	_ = db.Model(&User{}).Count(&n)
	fmt.Printf("提交后 users=%d\n", n)

	fmt.Println("======== 中途失败自动回滚 ========")
	err = db.Transaction(func(tx *gorm.DB) error {
		u := User{Name: "bob", Email: "bob@example.com"}
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		// 【关键】返回 error 即回滚，bob 不会留下。
		//return error 来告诉 GORM：要不要回滚
		return errors.New("模拟业务失败")
	})
	fmt.Printf("事务返回: %v\n", err)
	var bob User
	if errors.Is(db.First(&bob, "name = ?", "bob").Error, gorm.ErrRecordNotFound) {
		fmt.Println("bob 不存在（已回滚）")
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
  go run "05_进阶常用/01_事务.go"

预期：alice+profile 提交成功；bob 那段报「模拟业务失败」，随后 First bob 为 RecordNotFound。
小练习：把闭包里第二次 Create 改成用外层 db 而不是 tx，观察回滚是否还能包住它。
*/
