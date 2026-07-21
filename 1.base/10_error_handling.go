// ============================================================
// 10 | 错误处理：返回 error，而不是 try/catch
// 前端类比：更像 Result/Either 显式传递；无异常控制流（panic 仅极端情况）
// 要点：error 接口、哨兵错误、fmt.Errorf %w、errors.Is/As、panic/recover
// 运行：go run 10_error_handling.go
// ============================================================

package main

import (
	"errors"
	"fmt"
)

// ========== 1. error 本质是接口 ==========
// type error interface { Error() string }
// 【关键】约定：函数最后返回值是 error；成功时 error == nil

// 哨兵错误（sentinel）：包级可比较的错误变量
var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid argument")
)

// 自定义错误类型：携带结构化信息
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

func findUser(id int) (string, error) {
	if id <= 0 {
		return "", ErrInvalid
	}
	if id != 1 {
		return "", ErrNotFound
	}
	return "Tom", nil
}

func validateName(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Message: "required"}
	}
	return nil
}

// wrapDemo：用 %w 包装错误，保留错误链
func wrapDemo(id int) error {
	_, err := findUser(id)
	if err != nil {
		// 【关键】%w 才能被 errors.Is / errors.As 沿着链解开
		return fmt.Errorf("wrapDemo(id=%d): %w", id, err)
	}
	return nil
}

func main() {
	// ========== 2. 经典 if err != nil 模式 ==========
	// 【对比前端】不是 try { } catch；每次调用后立刻检查
	name, err := findUser(1)
	if err != nil {
		fmt.Println("unexpected:", err)
		return
	}
	fmt.Println("user:", name)

	_, err = findUser(9)
	if err != nil {
		fmt.Println("expected error:", err)
	}

	// ========== 3. errors.Is：判断是否（包装后的）某哨兵错误【关键】==========
	err = wrapDemo(9)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("errors.Is ErrNotFound: true | full:", err)
	}

	// ========== 4. errors.As：从错误链提取自定义类型【关键】==========
	err = validateName("")
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Println("errors.As ValidationError:", ve.Field, ve.Message)
	}

	// ========== 5. 包装 vs 不包装 ==========
	// fmt.Errorf("...: %v", err)  → 只拼字符串，切断错误链
	// fmt.Errorf("...: %w", err)  → 包装，保留链，推荐
	root := ErrInvalid
	broken := fmt.Errorf("broken: %v", root)
	wrapped := fmt.Errorf("wrapped: %w", root)
	fmt.Println("Is broken?", errors.Is(broken, ErrInvalid))   // false
	fmt.Println("Is wrapped?", errors.Is(wrapped, ErrInvalid)) // true

	// ========== 6. panic / recover：不是日常错误处理 ==========
	// 【对比前端】类似抛未捕获异常；只用于真正的「程序不应继续」或库边界保护
	// 业务可预期失败 → 返回 error
	// 严重不变量破坏 → panic
	safeCall()

	fmt.Println("10 | 错误处理完成")
}

func safeCall() {
	defer func() {
		// recover 只能在 defer 中调用，用于捕获本 goroutine 的 panic
		if r := recover(); r != nil {
			fmt.Println("recovered panic:", r)
		}
	}()
	mustPositive(-1)
}

func mustPositive(n int) {
	if n <= 0 {
		panic(fmt.Sprintf("n must be positive, got %d", n))
	}
}
