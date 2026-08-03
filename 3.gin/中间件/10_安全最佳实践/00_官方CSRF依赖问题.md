# 官网 CSRF 示例的依赖问题

同步日期：2026-07-22。

Gin 官方“安全最佳实践”页面引用 `github.com/gin-contrib/csrf`，但该 GitHub 仓库当前不存在，执行 `go get github.com/gin-contrib/csrf` 会返回 `Repository not found`。

本目录选择保留官网代码和 API，方便逐行对照，不擅自替换成行为不同的第三方实现。因此：

- `02_CSRF保护.go` 暂时不能编译运行；
- 根 `go.mod` 不会声明这个无法解析的模块；
- 其他示例不受影响，可以按单文件或叶子目录运行；
- 等官网修复链接或发布对应仓库后，再补入真实依赖。

