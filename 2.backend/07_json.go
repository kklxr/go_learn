// ============================================================
// 07 | encoding/json（序列化 / 反序列化）
// ------------------------------------------------------------
// 学习目标：
//   1. 能用 Marshal / Unmarshal 在 struct 与 JSON 间转换
//   2. 会写 struct tag（json:"name"），控制字段名与忽略
//   3. 知道 interface{} 解码时数字变成 float64 的坑
// 前端类比：JSON.stringify / JSON.parse；
//           Go 更强调先有类型（struct），而不是任意对象
// 要点：
//   - Marshal → []byte；Unmarshal(data, &v) 必须传指针
//   - tag: `json:"user_name"` / `json:"-"` / `json:"age,omitempty"`
//   - Decoder/Encoder 适合流式（HTTP Body）
//   - 【易错】json.Number / 先 Unmarshal 到 map[string]any 时数字是 float64
// 企业用途：几乎所有 HTTP API 的请求体/响应体
// 运行：go run 07_json.go
// ============================================================

package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// User JSON 字段映射示例
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"` // 空则省略
	Password string `json:"-"`               // 永不序列化
	age      int    // 未导出：不会出现在 JSON 里
}

func main() {
	// ========== 1. Marshal：Go → JSON ==========
	u := User{ID: 1, Name: "Tom", Email: "tom@example.com", Password: "secret", age: 20}
	bs, err := json.Marshal(u)
	if err != nil {
		panic(err)
	}
	fmt.Println("marshal:", string(bs)) // 无 password、无 age

	// 美化输出
	pretty, _ := json.MarshalIndent(u, "", "  ")
	fmt.Println("pretty:\n", string(pretty))

	// ========== 2. Unmarshal：JSON → Go【关键】==========
	// 【对比前端】JSON.parse 得到任意对象；这里必须先有接收类型
	raw := []byte(`{"id":2,"name":"Jerry","email":"jerry@example.com"}`)
	var u2 User
	if err := json.Unmarshal(raw, &u2); err != nil { // 必须 &u2
		panic(err)
	}
	fmt.Printf("unmarshal: %+v\n", u2)

	// ========== 3. map / any 与数字陷阱【易错】==========
	var m map[string]any
	_ = json.Unmarshal([]byte(`{"n":1,"ok":true}`), &m)
	fmt.Printf("map n type=%T value=%v\n", m["n"], m["n"]) // float64(!)

	// ========== 4. Decoder：从 Reader 流式解码（HTTP 常用）==========
	r := strings.NewReader(`{"id":3,"name":"Amy"}`)
	var u3 User
	if err := json.NewDecoder(r).Decode(&u3); err != nil {
		panic(err)
	}
	fmt.Println("decoder:", u3.Name)

	// 切片
	var users []User
	_ = json.Unmarshal([]byte(`[{"id":1,"name":"a"},{"id":2,"name":"b"}]`), &users)
	fmt.Println("slice len:", len(users))

	fmt.Println("07 | json 完成")
}
