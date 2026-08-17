/*
本节：条件查询

学什么
  用 Where / Not / Or 组合条件；分清 struct 条件与 map 条件。

语法
  db.Where("name = ?", "alice").First(&user)
  db.Where("name = ? AND age >= ?", "alice", 18)
  db.Where(User{Name: "alice"}).Find(&users)           // struct：忽略零值
  db.Where(map[string]interface{}{"done": false}).Find(&todos) // map：零值生效
  db.Not("name = ?", "alice")
  db.Where("name = ?", "alice").Or("name = ?", "bob")

掌握
  1. ? 占位，禁止把用户输入拼进 SQL 字符串
  2. struct 条件会跳过零值；要查 0 / false / "" 必须用 map 或表达式
  3. 链式 Where 默认 AND

关键点
  - 【易错】Done: false 用 struct 查不到，这是零值陷阱
  - 对照 4.project：TodoFilter 用 *bool 就是为了区分「没传」和「传 false」
  - 内联条件 db.First(&u, "name = ?", "alice") 与 Where 等价

对照：https://gorm.io/zh_CN/docs/query.html#Conditions
*/
package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Todo struct {
	ID     uint
	UserID uint
	Title  string
	Done   bool
}

func main() {
	db := mustOpen()
	if err := db.AutoMigrate(&Todo{}); err != nil {
		log.Fatal(err)
	}
	_ = db.Create(&[]Todo{
		{UserID: 1, Title: "学 GORM", Done: false},
		{UserID: 1, Title: "写 README", Done: true},
		{UserID: 2, Title: "加 Comment", Done: false},
	}).Error

	fmt.Println("======== 表达式 Where ========")
	var byUser []Todo
	if err := db.Where("user_id = ?", 1).Find(&byUser).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Printf("user_id=1: %d 条\n", len(byUser))

	fmt.Println("======== 链式 AND / OR / Not ========")
	var orList []Todo
	_ = db.Where("user_id = ?", 1).Or("title = ?", "加 Comment").Find(&orList)
	fmt.Printf("user_id=1 OR 加 Comment: %d 条\n", len(orList))

	var notDone []Todo
	_ = db.Not("done = ?", true).Find(&notDone)
	fmt.Printf("Not done=true: %d 条\n", len(notDone))

	fmt.Println("======== 【易错】struct 零值会被忽略 ========")
	var structMiss []Todo
	// Done:false 是 bool 零值，GORM 不会把它放进 WHERE。
	_ = db.Where(Todo{Done: false}).Find(&structMiss)
	fmt.Printf("Where(Todo{Done:false}) 命中 %d 条（通常是全部，等于没过滤 Done）\n", len(structMiss))

	fmt.Println("======== map 可以表达 false ========")
	var mapHit []Todo
	_ = db.Where(map[string]interface{}{"done": false}).Find(&mapHit)
	fmt.Printf("Where(map done=false) 命中 %d 条（预期 2）\n", len(mapHit))

	fmt.Println("======== 指针区分「没传」和 false（第四章写法） ========")
	printFiltered(db, nil)
	f := false
	printFiltered(db, &f)
}

func printFiltered(db *gorm.DB, done *bool) {
	q := db.Model(&Todo{})
	if done != nil { // 【关键】nil 表示不过滤；非 nil 才 Where
		q = q.Where("done = ?", *done)
	}
	var list []Todo
	_ = q.Find(&list)
	if done == nil {
		fmt.Printf("filter done=nil → %d 条（不过滤）\n", len(list))
		return
	}
	fmt.Printf("filter done=%v → %d 条\n", *done, len(list))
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
  go run "03_CRUD/03_条件查询.go"

预期：struct{Done:false} 几乎不过滤；map{done:false} 命中 2 条；指针 nil 与 &false 结果不同。
小练习：用 Where("title LIKE ?", "%GORM%") 查出「学 GORM」。
*/
