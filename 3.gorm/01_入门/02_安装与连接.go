/*
本节：安装与连接

学什么
  用 gorm.Open 打开数据库，并用 Logger 把 SQL 打到终端。

语法
  import "github.com/glebarez/sqlite"
  import "gorm.io/gorm"
  db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
      Logger: logger.Default.LogMode(logger.Info),
  })
  sqlDB, err := db.DB()          // 取出底层 *sql.DB
  sqlDB.SetMaxOpenConns(1)

掌握
  1. 驱动与 GORM 核心分开：gorm.io/gorm + 某个 driver
  2. 本课用纯 Go SQLite（免 CGO）；第四章用 gorm.io/driver/mysql
  3. logger.Info 打印每条 SQL 和耗时，学习阶段务必打开

关键点
  - 内存库 + 连接池 > 1 = 多个互不相通的空库，教学示例固定 1 条连接
  - Silent / Error / Warn / Info 四级日志；生产常用 Warn，学习用 Info
  - go get gorm.io/gorm  gorm.io/driver/sqlite 是官网写法；Windows 无 CGO 时用 glebarez/sqlite

对照：https://gorm.io/zh_CN/docs/connecting_to_the_database.html
*/
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Product 官网快速入门同款模型，用来验证连接真的能读写。
type Product struct {
	ID    uint
	Code  string
	Price uint
}

func main() {
	// 【关键】第一个参数是「方言驱动」，第二个是 GORM 全局配置。
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		// Info：打印 SQL；Silent 则完全不打。第四章开发环境同样开 Info。
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time { // 可选：统一时间来源，测试时好控
			return time.Now()
		},
	})
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}

	// 【关键】GORM 的 *gorm.DB 包着标准库 *sql.DB；连接池参数打在后者上。
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("获取底层 sql.DB 失败: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Ping 失败: %v", err)
	}
	fmt.Println("连接成功（SQLite 内存库）")

	if err := db.AutoMigrate(&Product{}); err != nil {
		log.Fatal(err)
	}
	if err := db.Create(&Product{Code: "D42", Price: 100}).Error; err != nil {
		log.Fatal(err)
	}

	var p Product
	if err := db.First(&p, "code = ?", "D42").Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("读回: %+v\n", p)
}

/*
运行：
  cd 3.gorm
  go run "01_入门/02_安装与连接.go"

预期：打印「连接成功」；终端有 CREATE TABLE / INSERT / SELECT；读回 Code=D42 Price=100。
常见失败：用了 mattn/go-sqlite3 且本机无 CGO 会编译失败——本课已改用 glebarez。
小练习：把 LogMode 改成 logger.Silent，观察终端是否还打印 SQL。
*/
