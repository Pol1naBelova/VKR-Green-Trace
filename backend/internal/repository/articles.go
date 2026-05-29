package repository

import (
	"errors"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

type ArticleFilter struct {
	Status *models.ContentStatus
	Limit  int
	Offset int
}

func (r *ArticleRepository) Create(article *models.Article) error {
	return r.db.Create(article).Error
}

func (r *ArticleRepository) GetByID(id uint64) (*models.Article, error) {
	var article models.Article

	err := r.db.
		Preload("Author").
		Preload("Category").
		Preload("Tags").
		First(&article, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &article, nil
}

func (r *ArticleRepository) GetBySlug(slug string) (*models.Article, error) {
	var article models.Article

	err := r.db.
		Preload("Author").
		Preload("Category").
		Preload("Tags").
		First(&article, "slug = ?", slug).Error

	if err != nil {
		return nil, err
	}

	return &article, nil
}

func (r *ArticleRepository) List(filter ArticleFilter) ([]models.Article, error) {
	var articles []models.Article

	query := r.db.
		Model(&models.Article{}).
		Preload("Author").
		Preload("Category").
		Order("created_at DESC")

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	if err := query.Find(&articles).Error; err != nil {
		return nil, err
	}

	return articles, nil
}

func (r *ArticleRepository) Update(article *models.Article) error {
	return r.db.Save(article).Error
}

func (r *ArticleRepository) Delete(id uint64) error {
	result := r.db.Delete(&models.Article{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("article not found")
	}

	return nil
}

func (r *ArticleRepository) IncrementViews(id uint64) error {
	return r.db.Model(&models.Article{}).
		Where("id = ?", id).
		UpdateColumn("views_count", gorm.Expr("views_count + 1")).Error
}
