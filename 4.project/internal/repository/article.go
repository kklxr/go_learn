package repository

import (
	"errors"

	"go_learn/project/internal/model"

	"gorm.io/gorm"
)

// ArticleFilter 文章列表查询条件。
type ArticleFilter struct {
	UserID *uint
}

// ArticleRepository 文章表数据访问。
type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(article *model.Article) error {
	return r.db.Create(article).Error
}

func (r *ArticleRepository) GetByID(id uint) (*model.Article, error) {
	var article model.Article
	err := r.db.Preload("User").First(&article, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &article, err
}

func (r *ArticleRepository) List(limit, offset int, filter ArticleFilter) (PageResult[model.Article], error) {
	var articles []model.Article
	var total int64

	q := r.db.Model(&model.Article{})
	if filter.UserID != nil {
		q = q.Where("user_id = ?", *filter.UserID)
	}

	if err := q.Count(&total).Error; err != nil {
		return PageResult[model.Article]{}, err
	}
	if err := q.Preload("User").Order("id DESC").Limit(limit).Offset(offset).Find(&articles).Error; err != nil {
		return PageResult[model.Article]{}, err
	}
	return PageResult[model.Article]{Items: articles, Total: total}, nil
}

func (r *ArticleRepository) ListByUserID(userID uint, limit, offset int) (PageResult[model.Article], error) {
	return r.List(limit, offset, ArticleFilter{UserID: &userID})
}

func (r *ArticleRepository) Update(article *model.Article) error {
	return r.db.Save(article).Error
}

func (r *ArticleRepository) Delete(id uint) error {
	return r.db.Delete(&model.Article{}, id).Error
}
