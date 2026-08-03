// ============================================================
// 08 | 结构体与方法（struct + method）—— Go 的「面向对象」
// 前端类比：class 的字段+方法；嵌入 ≈ mixin/组合；Go 没有继承
// 要点：结构体、字段标签、嵌入、值接收者 vs 指针接收者【关键】
// 运行：go run 08_struct_method.go
/*
Go 语言中数组可以存储同一类型的数据，但在结构体中我们可以为不同项定义不同的数据类型。

结构体是由一系列具有相同类型或不同类型的数据构成的数据集合。

结构体表示一项记录，比如保存图书馆的书籍记录，每本书有以下属性：
*/
// ============================================================

package main

import "fmt"

// ========== 1. 定义结构体 ==========
// 【对比前端】像 class 的字段部分；方法另外用「接收者」绑定
type User struct {
	ID    int
	Name  string
	Email string
	age   int // 小写：包外不可见
}

// 字段标签（struct tag）：给编码/ORM/校验等库读的元数据
// 【对比前端】有点像装饰器元数据或序列化注解
type Product struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// ========== 2. 方法：带接收者的函数 ==========
// 【关键】方法不属于「类内部」，而是：func (接收者) MethodName(...)
// 值接收者：操作的是副本；指针接收者：可改原对象，也避免大结构拷贝

// Greet 值接收者：不修改 User，或结构很小、只读时常用
func (u User) Greet() string {
	return "Hi, I'm " + u.Name
}

// Birthday 指针接收者：需要修改字段时必须用指针
func (u *User) Birthday() {
	u.age++
}

// Age 只读访问未导出字段（同包示例）
func (u User) Age() int {
	return u.age
}

// ========== 3. 嵌入（embedding）= 组合，不是继承 ==========
// 【对比前端】类似 mixin / 对象展开组合；提升（promotion）让外层直接调内层方法
type Address struct {
	City string
}

func (a Address) Location() string {
	return a.City
}

type Employee struct {
	User    // 匿名嵌入：User 的字段/方法被提升到 Employee
	Address // 再嵌入 Address
	Title   string
}

func main() {
	// ========== 4. 创建与字面量 ==========
	u1 := User{ID: 1, Name: "Tom", Email: "tom@example.com", age: 20}
	u2 := User{Name: "Jerry"}    // 其余字段为零值
	u3 := &User{Name: "Pointer"} // 直接得到 *User

	fmt.Println(u1.Greet())
	fmt.Println(u2.Greet())

	// ========== 5. 值 vs 指针接收者的调用便利性 ==========
	// Go 会自动取址/解引用来匹配方法集（在可寻址变量上）
	u1.Birthday() // 等价于 (&u1).Birthday()
	fmt.Println("u1 age after Birthday:", u1.Age())

	u3.Birthday()
	fmt.Println("u3:", u3.Greet(), "age=", u3.Age())

	// 【易错】接口中方法集规则更严：见 09
	// 总结经验法则：
	//   - 需要改接收者 / 结构较大 → 指针接收者
	//   - 不可变语义、小结构 → 值接收者
	//   - 同一类型方法接收者尽量统一（别有的值有的指针，除非有意）

	// ========== 6. 嵌入与字段提升 ==========
	e := Employee{
		User:    User{Name: "Alice", age: 28},
		Address: Address{City: "Shanghai"},
		Title:   "Engineer",
	}
	// 可直接用提升后的方法/字段
	fmt.Println("employee greet:", e.Greet())   // 来自 User
	fmt.Println("employee city:", e.Location()) // 来自 Address
	fmt.Println("employee name:", e.Name)       // 提升字段
	fmt.Println("employee title:", e.Title)

	// 若多个嵌入体有同名字段/方法，需显式用 e.User.Name 消歧

	// ========== 7. 结构体是值类型 ==========
	// 【对比前端】对象默认引用；Go struct 赋值默认拷贝
	copyUser := u1
	copyUser.Name = "Changed"
	fmt.Println("原 u1.Name 仍是:", u1.Name, "副本:", copyUser.Name)

	// 想共享就用指针
	p := &u1
	p.Name = "Tom2"
	fmt.Println("通过指针改名:", u1.Name)

	// ========== 8. 匿名结构体（临时用）==========
	cfg := struct {
		Host string
		Port int
	}{Host: "localhost", Port: 8080}
	fmt.Println("anon struct:", cfg)

	fmt.Println("08 | 结构体与方法完成")
}
