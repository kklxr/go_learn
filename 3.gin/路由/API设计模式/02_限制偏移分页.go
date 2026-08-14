/*
本节：限制/偏移分页

学什么
  用 DefaultQuery 收 limit/offset，转 int 后做每页上限裁剪。

语法
  limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
  offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
  if limit > 100 { limit = 100 }
  c.JSON(200, gin.H{"data": items, "meta": gin.H{"limit": limit, "offset": offset, "total": total}})

掌握
  1. 分页参数放 query：?limit=20&offset=0
  2. DefaultQuery 给字符串默认值，再用 strconv.Atoi 转 int
  3. 必须给 limit 设上限，防止一次拉爆

关键点
  - 本例忽略了 Atoi 的 error，非法数字会得到 0
  - offset 越大查询越慢，大数据集改用下一节游标分页

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type Meta struct {
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
	Total  int `json:"total,omitempty"`
}

func main() {
	r := gin.Default()

	r.GET("/api/articles", func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if limit > 100 {
			limit = 100 // 限制每页大小
		}

		// articles, total := db.ListArticles(limit, offset)

		c.JSON(http.StatusOK, Response{
			Success: true,
			Data:    []gin.H{}, // articles
			Meta: &Meta{
				Limit:  limit,
				Offset: offset,
				Total:  0, // total
			},
		})
	})

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl `"http://localhost:8080/api/articles?limit=200&offset=20`"，预期 200 且 limit 被限制为 100。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
