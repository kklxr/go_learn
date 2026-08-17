/*
本节：创建

学什么
  用 Create 插入单条或批量记录，并用 Select / Omit 控制写入字段。

语法
  db.Create(&user)
  db.Create(&[]User{{Name: "a"}, {Name: "b"}})
  db.Select("Name").Create(&user)     // 只插入 Name
  db.Omit("Age").Create(&user)        // 插入时跳过 Age

掌握
  1. 传入指针，GORM 才能回填主键和时间戳
  2. 传入切片会批量 INSERT；钩子仍会对每条触发
  3. 用 map 创建不回填主键、不跑钩子、不保存关联

关键点
  - Create 必须取地址：db.Create(user) 编译能过但回填不到调用方
  - 零值字段仍会写入（与 Updates 不同）；不想写就用 Select/Omit
  - 第四章 repository.Create 就是一层 db.Create 包装

对照：https://gorm.io/zh_CN/docs/create.html
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	ID   uint
	Name string
	Age  int
	Role string `gorm:"default:user"`
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== 1. 单条 Create ========")
	u := User{Name: "alice", Age: 20}
	if err := db.Create(&u).Error; err != nil { // 【关键】必须 &u 才能回填 ID
		log.Fatal(err)
	}
	fmt.Printf("回填 ID=%d Role=%s（空 Role 走库默认值，SQLite 下读回可能仍为空，看终端 INSERT）\n", u.ID, u.Role)

	fmt.Println("======== 2. 批量 Create ========")
	users := []User{{Name: "bob", Age: 21}, {Name: "carol", Age: 22}}
	if err := db.Create(&users).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("批量回填 ID: %d, %d\n", users[0].ID, users[1].ID)

	fmt.Println("======== 3. Select 只写部分列 ========")
	onlyName := User{Name: "dave", Age: 99, Role: "admin"}
	if err := db.Select("Name").Create(&onlyName).Error; err != nil {
		log.Fatal(err)
	}
	var dave User
	_ = db.First(&dave, onlyName.ID)
	fmt.Printf("Select Name 后 Age=%d（应为 0，Age 未插入）\n", dave.Age)

	fmt.Println("======== 4. Omit 跳过列 ========")
	omitAge := User{Name: "erin", Age: 40, Role: "admin"}
	if err := db.Omit("Age").Create(&omitAge).Error; err != nil {
		log.Fatal(err)
	}
	var erin User
	_ = db.First(&erin, omitAge.ID)
	fmt.Printf("Omit Age 后 Age=%d Role=%s\n", erin.Age, erin.Role)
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
  go run "03_CRUD/01_创建.go"

预期：终端多条 INSERT；单条和批量都能看到回填 ID；Select/Omit 影响写入列。
小练习：改成 db.Create(u)（去掉 &），看 ID 是否还回填到调用方变量。
*/
