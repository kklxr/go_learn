// Package handler 处理 HTTP 请求：绑定参数、调用 Service、写统一响应。
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"go_learn/jwt/internal/apperror"
	"go_learn/jwt/internal/middleware"
	"go_learn/jwt/internal/model"
	"go_learn/jwt/internal/repository"
	"go_learn/jwt/internal/service"

	"github.com/gin-gonic/gin"
)

// Response 统一 API 信封，对齐 3.gin/API设计模式/01_一致响应格式.go。
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
	Total  int64 `json:"total"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Success: true, Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{Success: true, Data: data})
}

func OKPage(c *gin.Context, data interface{}, limit, offset int, total int64) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
		Meta:    &Meta{Limit: limit, Offset: offset, Total: total},
	})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Fail 直接写入结构化错误响应。
func Fail(c *gin.Context, err *apperror.AppError) {
	c.JSON(err.Status, Response{
		Success: false,
		Error:   &ErrorInfo{Code: err.Code, Message: err.Message},
	})
}

// ErrorHandler 捕获 c.Error() 链上的 AppError，对齐 3.gin 自定义错误类型示例。
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			Fail(c, appErr)
		} else {
			Fail(c, apperror.Internal(""))
		}
	}
}

// writeServiceError 把 service 返回的错误转为 HTTP 响应。
func writeServiceError(c *gin.Context, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		Fail(c, appErr)
		return
	}
	Fail(c, apperror.Internal(err.Error()))
}

// parsePagination 解析 limit/offset，limit 最大 100。
func parsePagination(c *gin.Context) (limit, offset int) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset, err = strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}

func parseUintParam(c *gin.Context, name string) (uint, error) {
	raw := c.Param(name)
	id64, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id64 == 0 {
		return 0, apperror.Validation("无效的 " + name)
	}
	return uint(id64), nil
}

func parseOptionalUintQuery(c *gin.Context, key string) (*uint, error) {
	raw := c.Query(key)
	if raw == "" {
		return nil, nil
	}
	id64, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id64 == 0 {
		return nil, apperror.Validation("无效的 " + key)
	}
	v := uint(id64)
	return &v, nil
}

func parseOptionalBoolQuery(c *gin.Context, key string) (*bool, error) {
	raw := c.Query(key)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, apperror.Validation("无效的 " + key)
	}
	return &v, nil
}

// requireUserID 从鉴权中间件写入的 Context 取出当前用户。受保护路由专用。
func requireUserID(c *gin.Context) (uint, bool) {
	id, ok := middleware.UserID(c)
	if !ok {
		Fail(c, apperror.ErrUnauthorized.WithMessage("未登录"))
		return 0, false
	}
	return id, true
}

// Health 健康检查，不依赖数据库，供负载均衡探活。
func Health(c *gin.Context) {
	OK(c, gin.H{"status": "ok"})
}

// UserHandler 用户相关 HTTP 处理。
type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	result, err := h.svc.List(limit, offset)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OKPage(c, result.Items, limit, offset, result.Total)
}

func (h *UserHandler) Get(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	user, err := h.svc.GetByID(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, user)
}

func (h *UserHandler) Update(c *gin.Context) {
	actorID, ok := requireUserID(c)
	if !ok {
		return
	}
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	var in model.UpdateUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	user, err := h.svc.Update(id, actorID, in)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, user)
}

func (h *UserHandler) Delete(c *gin.Context) {
	actorID, ok := requireUserID(c)
	if !ok {
		return
	}
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if err := h.svc.Delete(id, actorID); err != nil {
		writeServiceError(c, err)
		return
	}
	NoContent(c)
}

// ArticleHandler 文章相关 HTTP 处理。
type ArticleHandler struct {
	svc *service.ArticleService
}

func NewArticleHandler(svc *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

func (h *ArticleHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	userID, err := parseOptionalUintQuery(c, "user_id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	result, err := h.svc.List(limit, offset, repository.ArticleFilter{UserID: userID})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OKPage(c, result.Items, limit, offset, result.Total)
}

func (h *ArticleHandler) ListByUser(c *gin.Context) {
	userID, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	limit, offset := parsePagination(c)
	result, err := h.svc.ListByUserID(userID, limit, offset)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OKPage(c, result.Items, limit, offset, result.Total)
}

func (h *ArticleHandler) Create(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	var in model.CreateArticleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	article, err := h.svc.Create(userID, in)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	Created(c, article)
}

func (h *ArticleHandler) Get(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	article, err := h.svc.GetByID(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, article)
}

func (h *ArticleHandler) Update(c *gin.Context) {
	actorID, ok := requireUserID(c)
	if !ok {
		return
	}
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	var in model.UpdateArticleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	article, err := h.svc.Update(id, actorID, in)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, article)
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	actorID, ok := requireUserID(c)
	if !ok {
		return
	}
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if err := h.svc.Delete(id, actorID); err != nil {
		writeServiceError(c, err)
		return
	}
	NoContent(c)
}

// TodoHandler 待办相关 HTTP 处理。
type TodoHandler struct {
	svc *service.TodoService
}

func NewTodoHandler(svc *service.TodoService) *TodoHandler {
	return &TodoHandler{svc: svc}
}

func (h *TodoHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	userID, err := parseOptionalUintQuery(c, "user_id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	done, err := parseOptionalBoolQuery(c, "done")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	result, err := h.svc.List(limit, offset, repository.TodoFilter{UserID: userID, Done: done})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OKPage(c, result.Items, limit, offset, result.Total)
}

func (h *TodoHandler) Create(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	var in model.CreateTodoInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	todo, err := h.svc.Create(userID, in)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	Created(c, todo)
}

func (h *TodoHandler) Get(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	todo, err := h.svc.GetByID(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, todo)
}

func (h *TodoHandler) Update(c *gin.Context) {
	actorID, ok := requireUserID(c)
	if !ok {
		return
	}
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	var in model.UpdateTodoInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	todo, err := h.svc.Update(id, actorID, in)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, todo)
}

func (h *TodoHandler) SetDone(c *gin.Context) {
	actorID, ok := requireUserID(c)
	if !ok {
		return
	}
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	var in model.SetTodoDoneInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperror.Validation(err.Error()))
		return
	}
	todo, err := h.svc.SetDone(id, actorID, in.Done)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	OK(c, todo)
}

func (h *TodoHandler) Delete(c *gin.Context) {
	actorID, ok := requireUserID(c)
	if !ok {
		return
	}
	id, err := parseUintParam(c, "id")
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if err := h.svc.Delete(id, actorID); err != nil {
		writeServiceError(c, err)
		return
	}
	NoContent(c)
}
