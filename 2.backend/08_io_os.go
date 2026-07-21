// ============================================================
// 08 | io / os（读写与文件）
// ------------------------------------------------------------
// 学习目标：
//   1. 理解 io.Reader / io.Writer 是 Go I/O 的核心抽象
//   2. 能用 os 读写本地文件，并用 defer Close
//   3. 会用 io.Copy / os.ReadFile / os.WriteFile 等常见 API
// 前端类比：Node.js fs；浏览器 File API 只能碰用户选的文件；
//           后端直接操作服务器磁盘（权限与路径要当心）
// 要点：
//   - 很多类型实现了 Reader/Writer（文件、缓冲、HTTP Body、字符串）
//   - 打开的文件务必 Close；习惯 defer f.Close()
//   - 【易错】相对路径相对的是「进程工作目录」，不是源码文件目录
// 企业用途：读配置、写日志、处理上传落盘、管道拷贝
// 运行：go run 08_io_os.go
// ============================================================

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	// ========== 1. Reader / Writer 抽象【关键】==========
	// 【对比前端】不像「每种来源一套 API」；Go 用接口统一：能 Read 就能被到处用
	r := strings.NewReader("hello io")
	buf := make([]byte, 4)
	n, _ := r.Read(buf)
	fmt.Println("read chunk:", string(buf[:n]))

	var w strings.Builder // 实现了 Writer
	_, _ = io.WriteString(&w, "world")
	fmt.Println("builder:", w.String())

	// io.Copy：从 Reader 拷到 Writer（文件/网络常用）
	var out strings.Builder
	_, _ = io.Copy(&out, strings.NewReader("copy-me"))
	fmt.Println("copy:", out.String())

	// ========== 2. 文件读写 ==========
	dir := os.TempDir()
	path := filepath.Join(dir, "go_learn_08_demo.txt")

	// 快捷写法：一次写完 / 一次读完
	content := []byte("line1\nline2\n")
	if err := os.WriteFile(path, content, 0644); err != nil {
		panic(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Println("ReadFile:\n" + string(data))

	// 打开文件句柄（流式）
	f, err := os.Open(path) // 只读
	if err != nil {
		panic(err)
	}
	defer f.Close() // 【关键】释放句柄

	all, _ := io.ReadAll(f)
	fmt.Println("ReadAll:", string(all))

	// 创建/截断写入
	wf, err := os.Create(path) // 存在则清空
	if err != nil {
		panic(err)
	}
	defer wf.Close()
	_, _ = wf.WriteString("overwritten\n")

	// ========== 3. 路径与环境 ==========
	cwd, _ := os.Getwd()
	fmt.Println("cwd:", cwd)
	fmt.Println("temp file:", path)

	_ = os.Remove(path) // 清理演示文件
	fmt.Println("08 | io/os 完成")
}
