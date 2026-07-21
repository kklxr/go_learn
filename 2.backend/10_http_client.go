// ============================================================
// 10 | net/http Client（发起请求 + context 超时）
// ------------------------------------------------------------
// 学习目标：
//   1. 能用 http.Client / NewRequestWithContext 发请求
//   2. 会为单次请求或 Client 设置超时
//   3. 养成关闭 resp.Body、检查 StatusCode 的习惯
// 前端类比：fetch + AbortSignal；
//           Client 可复用连接（像长期用的 axios 实例）
// 要点：
//   - 不要用默认 http.Get 打生产（难设超时）；用自定义 Client
//   - NewRequestWithContext(ctx, method, url, body)
//   - 【易错】不读不关 Body 会泄漏连接；defer resp.Body.Close()
//   - 超时：Client.Timeout 或 context.WithTimeout
// 企业用途：调下游 HTTP/RPC 网关、第三方 API
// 运行：go run 10_http_client.go
// ============================================================

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	// ========== 1. 本地起一个慢/快接口，专供 Client 演示 ==========
	mux := http.NewServeMux()
	mux.HandleFunc("/fast", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"ok": "fast"})
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		fmt.Fprint(w, "slow")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	defer srv.Close()
	base := "http://" + ln.Addr().String()

	// ========== 2. 自定义 Client【关键】==========
	// 【对比前端】axios.create({ timeout: 1000 })
	client := &http.Client{
		Timeout: 100 * time.Millisecond, // 整次请求上限（含连接+读 body）
	}

	resp, err := client.Get(base + "/fast")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	fmt.Println("fast:", resp.StatusCode, string(data))

	// 慢接口会因 Client.Timeout 失败
	_, err = client.Get(base + "/slow")
	fmt.Println("slow with client timeout:", err)

	// ========== 3. 单次请求用 context（更灵活）【关键】==========
	// Client.Timeout 可仍保留；context 可按调用链取消
	client2 := &http.Client{} // 不设全局 Timeout，交给 ctx
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/slow", nil)
	if err != nil {
		panic(err)
	}
	_, err = client2.Do(req)
	fmt.Println("slow with ctx timeout:", err)

	// 成功路径
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second)
	defer cancel2()
	req2, _ := http.NewRequestWithContext(ctx2, http.MethodGet, base+"/fast", nil)
	resp2, err := client2.Do(req2)
	if err != nil {
		panic(err)
	}
	defer resp2.Body.Close()
	body, _ := io.ReadAll(resp2.Body)
	fmt.Println("fast with ctx:", string(body))

	fmt.Println("10 | http client 完成")
}
