/*
本节：连接 MySQL

学什么
  用 MySQL 驱动、DSN 和连接池参数打开 GORM，写法对齐第四章 database.Connect。

语法
  dsn := "user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
  db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
      Logger: logger.Default.LogMode(logger.Info),
  })
  sqlDB, _ := db.DB()
  sqlDB.SetMaxOpenConns(25)
  sqlDB.SetMaxIdleConns(5)
  sqlDB.SetConnMaxLifetime(time.Hour)

掌握
  1. DSN 里 charset=utf8mb4、parseTime=True 几乎必开（时间列才能扫进 time.Time）
  2. 连接池打在 *sql.DB 上，不是 *gorm.DB
  3. 第四章默认 root:root@127.0.0.1:3306/golearn，与 docker-compose 对齐

关键点
  - 本课未启动 MySQL 时打印说明后退出，不 panic，方便先把 SQLite 课跑完
  - loc=Local 按本机时区解析 DATETIME；与服务器时区不一致时会对齐错时间
  - 生产按 QPS 调 MaxOpenConns，第一阶段记住「有这么个旋钮」即可

对照：https://gorm.io/zh_CN/docs/connecting_to_the_database.html
第四章：4.project/internal/database/database.go
*/
package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 【关键】与 4.project/internal/config DSN() 同一格式。
	dsn := "root:root@tcp(127.0.0.1:3306)/golearn?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		fmt.Println("未连上 MySQL，这节可以先跳过，把后面的 SQLite 课学完。")
		fmt.Println("启动方式：")
		fmt.Println("  cd ../4.project")
		fmt.Println("  docker compose up -d")
		fmt.Println("然后重新运行本文件。")
		fmt.Printf("原始错误: %v\n", err)
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("获取底层 sql.DB 失败: %v", err)
	}

	// 【关键】连接池：对照 4.project/internal/database/database.go
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		fmt.Printf("Ping 失败（容器可能还在启动）: %v\n", err)
		return
	}

	var version string
	if err := db.Raw("SELECT VERSION()").Scan(&version).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("已连接 MySQL，版本: %s\n", version)
	fmt.Println("DSN 与连接池写法已与第四章 database.Connect 对齐。")
}

/*
运行（先可选启动 MySQL）：
  cd 4.project && docker compose up -d
  cd ../3.gorm
  go run "01_入门/03_连接MySQL.go"

预期：打印 MySQL 版本号。未启动时打印跳过说明，退出码 0。
常见失败：3306 被本机其它 MySQL 占用；密码不是 root；数据库名不是 golearn。
小练习：打开 4.project/internal/database/database.go，逐行对照本课的 Open / 连接池 / Logger。
*/
