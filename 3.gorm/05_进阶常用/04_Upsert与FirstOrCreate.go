/*
本节：Upsert 与 FirstOrCreate

学什么
  解决这个高频业务需求：有这条数据就拿出来，没有就新建；以及冲突时更新（OnConflict）。
	FirstOrCreate：单条记录「查不到则新建」
	OnConflict(Upsert)：数据库原生能力，唯一键冲突的时候执行更新（Upsert）

	Attrs 只创建的时候生效
	找不到记录：新建，把 Attrs 的字段写入数据库
	已经存在记录：Attrs 的字段完全忽略，不做任何更新

	Assign 找到也更新
	找不到记录：新建，把 Assign 的字段写入数据库
	已经存在记录：Assign 的字段更新到已有记录

语法
  db.Where(User{Email: "a@x"}).FirstOrCreate(&user)
  db.Where(User{Email: "a@x"}).Attrs(User{Name: "alice"}).FirstOrCreate(&user)
  db.Where(User{Email: "a@x"}).Assign(User{Name: "alice"}).FirstOrCreate(&user)
  db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&users)

掌握
  1. FirstOrCreate：找到就返回，找不到就按结构体 Create
  2. Attrs：仅在创建时采用；找到已有记录不改
  3. Assign：无论找到与否都把这些字段写上（找到则 Update）

关键点
  - FirstOrCreate 的 Where 条件应能唯一确定一行，否则 First 语义含糊
  - OnConflict 依赖唯一索引；SQLite / MySQL 语法不同，看终端 SQL
  - 并发下 FirstOrCreate 仍可能撞唯一键，需要再处理 duplicate

对照：https://gorm.io/zh_CN/docs/create.html#Upsert
https://gorm.io/zh_CN/docs/advanced_query.html#FirstOrCreate
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type User struct {
	ID    uint
	Email string `gorm:"uniqueIndex"`
	Name  string
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("======== FirstOrCreate 第一次：创建 ========")
	var u User
	// 查到了 →直接赋值给 u，不会修改数据库，RowsAffected = 0
	// 没查到 →把 Where 条件 + 第二个参数里面字段拼起来，执行 Create 插入，RowsAffected = 1
	tx := db.Where(User{Email: "alice@example.com"}).FirstOrCreate(&u, User{Name: "alice"})
	if tx.Error != nil {
		log.Fatal(tx.Error)
	}
	// RowsAffected 刚刚新建了一条
	fmt.Printf("RowsAffected=%d ID=%d Name=%s（1 表示新建）\n", tx.RowsAffected, u.ID, u.Name)

	fmt.Println("======== FirstOrCreate 第二次：已存在 ========")
	var u2 User
	tx = db.Where(User{Email: "alice@example.com"}).FirstOrCreate(&u2, User{Name: "另一个名字"})
	fmt.Printf("RowsAffected=%d Name=%s（0 且 Name 仍是 alice）\n", tx.RowsAffected, u2.Name)

	fmt.Println("======== Attrs 只在创建时生效 ========")
	var a User
	_ = db.Where(User{Email: "alice@example.com"}).
		Attrs(User{Name: "不会覆盖"}).
		FirstOrCreate(&a)
	fmt.Printf("Attrs 后 Name=%s\n", a.Name)

	fmt.Println("======== Assign 找到也会更新 ========")
	var b User
	_ = db.Where(User{Email: "alice@example.com"}).
		Assign(User{Name: "已改名"}).
		FirstOrCreate(&b)
	fmt.Printf("Assign 后 Name=%s\n", b.Name)

	fmt.Println("======== OnConflict 批量 Upsert ========")
	users := []User{
		{Email: "alice@example.com", Name: "upsert-alice"},
		{Email: "bob@example.com", Name: "bob"},
	}
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoUpdates: clause.AssignmentColumns([]string{"name"}),
	}).Create(&users).Error; err != nil {
		log.Fatal(err)
	}
	var all []User
	_ = db.Order("id").Find(&all)
	for _, x := range all {
		fmt.Printf("  %+v\n", x)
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
  go run "05_进阶常用/04_Upsert与FirstOrCreate.go"

预期：第一次 RowsAffected=1；第二次=0 且名字不变；Assign 改名；OnConflict 后 alice 变成 upsert-alice，并多出 bob。
小练习：把 Assign 换成 Attrs 再跑一遍，确认已存在时名字不变。
*/
