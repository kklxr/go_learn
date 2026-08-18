/*
本节：Context 与 Session

学什么
  WithContext：给数据库请求带上超时、取消能力
	Session：临时开启 / 关闭一些查询配置，只作用于本次链式调用，不会改动全局 db 对象
	// DryRun：只生成 SQL、不去数据库执行
	// SkipHooks 跳过钩子
	// SkipDefaultTransaction 关闭默认事务


语法
  db.WithContext(ctx).First(&user, id)
  db.Session(&gorm.Session{DryRun: true}).First(&user, 1)
  db.Session(&gorm.Session{SkipDefaultTransaction: true}).Create(&users)
  db.Session(&gorm.Session{SkipHooks: true}).Create(&user)

掌握
  1. HTTP 请求取消时应让 SQL 停下来：把 c.Request.Context() 传下去
  2. DryRun 只生成 SQL 不执行，适合看语句、写测试
  3. GORM 写操作默认包一层事务；批量导入可 SkipDefaultTransaction 减开销

关键点
  - WithContext 返回新的 *gorm.DB，不改原 db
  - DryRun 时 Statement.SQL.String() 能拿到语句
  - 第四章第一阶段还没往下传 ctx，进工程化阶段再补

对照：https://gorm.io/zh_CN/docs/context.html
https://gorm.io/zh_CN/docs/session.html
*/
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	ID   uint
	Name string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&User{Name: "alice"}).Error

	fmt.Println("======== WithContext：可取消 ========")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var u User
	if err := db.WithContext(ctx).First(&u, 1).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("带 ctx 查询: %+v\n", u)

	fmt.Println("======== DryRun：只看 SQL 不执行 ========")
	stmt := db.Session(&gorm.Session{DryRun: true}).First(&User{}, 1).Statement
	fmt.Printf("DryRun SQL: %s | vars=%v\n", stmt.SQL.String(), stmt.Vars)

	fmt.Println("======== SkipHooks ========")
	if err := db.Session(&gorm.Session{SkipHooks: true}).Create(&User{Name: "bob"}).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("SkipHooks 创建 bob 完成（本模型无钩子，语法演示）")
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
  go run "05_进阶常用/07_Context与Session.go"

预期：First 成功；DryRun 打印 SELECT ... WHERE id = ?；bob 被插入。
小练习：把超时改成 1ns，观察 WithContext 是否返回 context deadline exceeded。
*/
