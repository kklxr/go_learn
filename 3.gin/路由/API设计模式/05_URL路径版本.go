/*
本节：URL 路径版本

学什么
  用两个 Group 把 v1/v2 拆成不同前缀，同一资源可以返回不同 JSON 结构。

语法
  v1 := r.Group("/api/v1")
  v1.GET("/users", handlerV1)    // /api/v1/users
  v2 := r.Group("/api/v2")
  v2.GET("/users", handlerV2)    // /api/v2/users

掌握
  1. 版本写在路径里，curl 一眼能看出来
  2. 各组独立注册，handler 互不影响，便于改 v2 结构而不动 v1
  3. 这就是 09_路由分组 在版本管理上的用法

关键点
  - /api/v1 是公开契约，上线后不要改前缀含义
  - 路径不同就是不同路由，不会因为都叫 /users 而冲突

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		v1.GET("/users", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"version": "v1", "users": []string{}})
		})
	}

	v2 := r.Group("/api/v2")
	{
		v2.GET("/users", func(c *gin.Context) {
			// v2 返回不同的数据结构
			c.JSON(http.StatusOK, gin.H{
				"version": "v2",
				"data":    []gin.H{},
				"meta":    gin.H{"total": 0},
			})
		})
	}

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl http://localhost:8080/api/v1/users；curl http://localhost:8080/api/v2/users，预期结构不同。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
