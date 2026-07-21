// ============================================================
// 09 | net/http Server（接收请求的一方）
// ------------------------------------------------------------
// 学习目标：
//   1. 能用标准库写出最小 HTTP 服务（Handler / HandleFunc）
//   2. 理解 Handler 接口与中间件（包装 Handler）的雏形
//   3. 会启动服务并用 Shutdown 优雅退出（本课演示不挂死）
// 前端类比：你是「后厨接电话」；fetch 是打电话的一方；
//           像极简 Express：路由 + req/res
// 要点：
//   - http.HandleFunc(path, func(w,r))；w 写响应，r 读请求
//   - http.Handler 接口：ServeHTTP(ResponseWriter, *Request)
//   - r.Context() 随请求取消（客户端断开/超时会取消）
//   - 【易错】默认 Server 无超时；生产要设 ReadHeaderTimeout 等
// 企业用途：所有 HTTP API 服务的地基（框架底层仍是这些）
// 运行：go run 09_http_server.go
// ============================================================

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()

	// ========== 1. HandleFunc：最常见写法 ==========
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		// 【对比前端】res.status().json(...)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "pong")
	})

	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "world"
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "hello, " + name,
		})
	})

	// ========== 2. 中间件雏形：包装 Handler【关键】==========
	// 【对比前端】Express middleware (req,res,next)
	logged := logging(mux)

	// ========== 3. 启动 Server（随机端口，便于演示后退出）==========
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{
		Handler:           logged,
		ReadHeaderTimeout: 3 * time.Second, // 生产习惯：设超时
	}

	go func() {
		fmt.Println("listening on", ln.Addr().String())
		// 【关键】ListenAndServe 会阻塞；放 goroutine，主流程去发请求再 Shutdown
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	// 客户端自测
	base := "http://" + ln.Addr().String()
	resp, err := http.Get(base + "/ping")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 16)
	n, _ := resp.Body.Read(buf)
	fmt.Println("GET /ping =>", resp.StatusCode, string(buf[:n]))

	resp2, err := http.Get(base + "/hello?name=Go")
	if err != nil {
		panic(err)
	}
	defer resp2.Body.Close()
	var body map[string]string
	_ = json.NewDecoder(resp2.Body).Decode(&body)
	fmt.Println("GET /hello =>", body)

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)

	fmt.Println("09 | http server 完成")
}

// logging 中间件：请求前后打日志
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("  %s %s %s\n", r.Method, r.URL.Path, time.Since(start))
	})
}
