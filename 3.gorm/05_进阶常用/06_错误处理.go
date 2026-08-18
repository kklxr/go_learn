/*
本节：错误处理

学什么
  区分「记录不存在」和真错误；会看 RowsAffected。

语法
  err := db.First(&user, id).Error
  if errors.Is(err, gorm.ErrRecordNotFound) { ... }
  result := db.Delete(&User{}, id)
  result.Error
  result.RowsAffected

掌握
  1. First/Take/Last 找不到 → ErrRecordNotFound
  2. Find 找不到 → 空切片且 Error 为 nil
  3. 第四章 repository 把 not found 转成 (*T, nil) 里的 nil 指针，让 service 返回 404

关键点
  - 不要用 err != nil 把「没找到」和「数据库挂了」一锅炖
  - RowsAffected=0 也可能 Error=nil（删了不存在的 id）
  - errors.Is 才能穿过 wrap；不要 == 比较

对照：https://gorm.io/zh_CN/docs/error_handling.html
第四章：4.project/internal/repository/user.go GetByID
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
	ID   uint
	Name string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&User{Name: "alice"}).Error

	fmt.Println("======== GetByID 对齐第四章 ========")
	u, err := getByID(db, 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("id=1 → %+v\n", u)

	u, err = getByID(db, 999)
	if err != nil {
		log.Fatal(err)
	}
	if u == nil {
		fmt.Println("id=999 → (nil, nil)，service 层据此返回 NOT_FOUND")
	}

	fmt.Println("======== RowsAffected ========")
	// 执行 Create / Update / Delete 不会返回 ErrRecordNotFound
	/*
	返回的是 *gorm.DB 对象（习惯叫 result），两个重要字段：
result.Error：有没有发生数据库异常（网络、SQL 语法、权限）
result.RowsAffected：这条 SQL 实际改动了多少行
	*/

	result := db.Delete(&User{}, 999)
	fmt.Printf("删不存在的行: Error=%v RowsAffected=%d\n", result.Error, result.RowsAffected)

	result = db.Model(&User{}).Where("name = ?", "alice").Update("name", "ALICE")
	fmt.Printf("更新 alice: Error=%v RowsAffected=%d\n", result.Error, result.RowsAffected)
}

// getByID 与 4.project UserRepository.GetByID 同一约定：找不到返回 nil, nil。
func getByID(db *gorm.DB, id uint) (*User, error) {
	var user User
	err := db.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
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
  go run "05_进阶常用/06_错误处理.go"

预期：id=1 打出 alice；id=999 打印 (nil, nil)；Delete 999 的 RowsAffected=0。
小练习：给 getByID 加上 Preload，模仿 article repository 的 GetByID。
*/
