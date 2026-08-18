// Package service 承载业务规则：校验、组合、错误语义转换。
package service

import (
	"strings"

	"go_learn/jwt/internal/apperror"
	"go_learn/jwt/internal/model"
	"go_learn/jwt/internal/repository"
)

// UserService 用户业务逻辑。
type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperror.ErrNotFound.WithMessage("用户不存在")
	}
	return user, nil
}

func (s *UserService) List(limit, offset int) (repository.PageResult[model.User], error) {
	return s.repo.List(limit, offset)
}

func (s *UserService) Update(id, actorID uint, in model.UpdateUserInput) (*model.User, error) {
	if id != actorID {
		return nil, apperror.ErrForbidden.WithMessage("只能修改自己的资料")
	}
	user, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if in.Username != nil {
		user.Username = strings.TrimSpace(*in.Username)
	}
	if in.Email != nil {
		user.Email = strings.TrimSpace(strings.ToLower(*in.Email))
	}

	if err := s.repo.Update(user); err != nil {
		if isDuplicateKey(err) {
			return nil, apperror.ErrConflict.WithMessage("username 或 email 已存在")
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) Delete(id, actorID uint) error {
	if id != actorID {
		return apperror.ErrForbidden.WithMessage("只能删除自己的账号")
	}
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// isDuplicateKey 判断 MySQL 唯一索引冲突。
func isDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "1062")
}

// ArticleService 文章业务逻辑。
type ArticleService struct {
	articles *repository.ArticleRepository
	users    *repository.UserRepository
}

func NewArticleService(articles *repository.ArticleRepository, users *repository.UserRepository) *ArticleService {
	return &ArticleService{articles: articles, users: users}
}

func (s *ArticleService) ensureUserExists(userID uint) error {
	ok, err := s.users.Exists(userID)
	if err != nil {
		return err
	}
	if !ok {
		return apperror.ErrBadRequest.WithMessage("user_id 对应的用户不存在")
	}
	return nil
}

func (s *ArticleService) Create(userID uint, in model.CreateArticleInput) (*model.Article, error) {
	if err := s.ensureUserExists(userID); err != nil {
		return nil, err
	}
	article := &model.Article{
		UserID:  userID, // 归属以 JWT 为准，忽略客户端伪造的 user_id
		Title:   strings.TrimSpace(in.Title),
		Content: strings.TrimSpace(in.Content),
	}
	if err := s.articles.Create(article); err != nil {
		return nil, err
	}
	return s.articles.GetByID(article.ID)
}

func (s *ArticleService) GetByID(id uint) (*model.Article, error) {
	article, err := s.articles.GetByID(id)
	if err != nil {
		return nil, err
	}
	if article == nil {
		return nil, apperror.ErrNotFound.WithMessage("文章不存在")
	}
	return article, nil
}

func (s *ArticleService) List(limit, offset int, filter repository.ArticleFilter) (repository.PageResult[model.Article], error) {
	if filter.UserID != nil {
		if err := s.ensureUserExists(*filter.UserID); err != nil {
			return repository.PageResult[model.Article]{}, err
		}
	}
	return s.articles.List(limit, offset, filter)
}

func (s *ArticleService) ListByUserID(userID uint, limit, offset int) (repository.PageResult[model.Article], error) {
	if err := s.ensureUserExists(userID); err != nil {
		return repository.PageResult[model.Article]{}, err
	}
	return s.articles.ListByUserID(userID, limit, offset)
}

func (s *ArticleService) Update(id, actorID uint, in model.UpdateArticleInput) (*model.Article, error) {
	article, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(article.UserID, actorID); err != nil {
		return nil, err
	}

	if in.Title != nil {
		article.Title = strings.TrimSpace(*in.Title)
	}
	if in.Content != nil {
		article.Content = strings.TrimSpace(*in.Content)
	}

	if err := s.articles.Update(article); err != nil {
		return nil, err
	}
	return s.articles.GetByID(article.ID)
}

func (s *ArticleService) Delete(id, actorID uint) error {
	article, err := s.GetByID(id)
	if err != nil {
		return err
	}
	if err := ensureOwner(article.UserID, actorID); err != nil {
		return err
	}
	return s.articles.Delete(id)
}

// TodoService 待办业务逻辑。
type TodoService struct {
	todos *repository.TodoRepository
	users *repository.UserRepository
}

func NewTodoService(todos *repository.TodoRepository, users *repository.UserRepository) *TodoService {
	return &TodoService{todos: todos, users: users}
}

func (s *TodoService) ensureUserExists(userID uint) error {
	ok, err := s.users.Exists(userID)
	if err != nil {
		return err
	}
	if !ok {
		return apperror.ErrBadRequest.WithMessage("user_id 对应的用户不存在")
	}
	return nil
}

func (s *TodoService) Create(userID uint, in model.CreateTodoInput) (*model.Todo, error) {
	if err := s.ensureUserExists(userID); err != nil {
		return nil, err
	}
	todo := &model.Todo{
		UserID: userID,
		Title:  strings.TrimSpace(in.Title),
		Done:   in.Done,
	}
	if err := s.todos.Create(todo); err != nil {
		return nil, err
	}
	return s.todos.GetByID(todo.ID)
}

func (s *TodoService) GetByID(id uint) (*model.Todo, error) {
	todo, err := s.todos.GetByID(id)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, apperror.ErrNotFound.WithMessage("待办不存在")
	}
	return todo, nil
}

func (s *TodoService) List(limit, offset int, filter repository.TodoFilter) (repository.PageResult[model.Todo], error) {
	if filter.UserID != nil {
		if err := s.ensureUserExists(*filter.UserID); err != nil {
			return repository.PageResult[model.Todo]{}, err
		}
	}
	return s.todos.List(limit, offset, filter)
}

func (s *TodoService) Update(id, actorID uint, in model.UpdateTodoInput) (*model.Todo, error) {
	todo, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(todo.UserID, actorID); err != nil {
		return nil, err
	}

	if in.Title != nil {
		todo.Title = strings.TrimSpace(*in.Title)
	}
	if in.Done != nil {
		todo.Done = *in.Done
	}

	if err := s.todos.Update(todo); err != nil {
		return nil, err
	}
	return s.todos.GetByID(todo.ID)
}

func (s *TodoService) SetDone(id, actorID uint, done bool) (*model.Todo, error) {
	return s.Update(id, actorID, model.UpdateTodoInput{Done: &done})
}

func (s *TodoService) Delete(id, actorID uint) error {
	todo, err := s.GetByID(id)
	if err != nil {
		return err
	}
	if err := ensureOwner(todo.UserID, actorID); err != nil {
		return err
	}
	return s.todos.Delete(id)
}

// ensureOwner 鉴权（你是谁）之后的授权（你能不能动这条数据）。RBAC 角色留给后续阶段。
func ensureOwner(ownerID, actorID uint) error {
	if ownerID != actorID {
		return apperror.ErrForbidden.WithMessage("只能操作自己的资源")
	}
	return nil
}
