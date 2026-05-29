package usecase

import (
	"errors"
	"time"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type ArticleUsecase struct {
	articles *repository.ArticleRepository
}

func NewArticleUsecase(articles *repository.ArticleRepository) *ArticleUsecase {
	return &ArticleUsecase{articles: articles}
}

type CreateArticleInput struct {
	Title         string
	Slug          string
	Content       string
	PreviewText   string
	CoverImageURL string
	Status        models.ContentStatus
	AuthorID      *uint64
}

func (u *ArticleUsecase) Create(input CreateArticleInput) (*models.Article, error) {
	if input.Title == "" {
		return nil, errors.New("article title is required")
	}

	if input.Slug == "" {
		return nil, errors.New("article slug is required")
	}

	if input.Content == "" {
		return nil, errors.New("article content is required")
	}

	if input.Status == "" {
		input.Status = models.ContentStatusDraft
	}

	article := &models.Article{
		Title:         input.Title,
		Slug:          input.Slug,
		Content:       input.Content,
		PreviewText:   input.PreviewText,
		CoverImageURL: input.CoverImageURL,
		Status:        input.Status,
		AuthorID:      input.AuthorID,
	}

	if input.Status == models.ContentStatusPublished {
		now := time.Now()
		article.PublishedAt = &now
	}

	if err := u.articles.Create(article); err != nil {
		return nil, err
	}

	return article, nil
}

func (u *ArticleUsecase) List(filter repository.ArticleFilter) ([]models.Article, error) {
	return u.articles.List(filter)
}

func (u *ArticleUsecase) GetByID(id uint64) (*models.Article, error) {
	article, err := u.articles.GetByID(id)
	if err != nil {
		return nil, err
	}

	_ = u.articles.IncrementViews(id)

	return article, nil
}

func (u *ArticleUsecase) GetBySlug(slug string) (*models.Article, error) {
	article, err := u.articles.GetBySlug(slug)
	if err != nil {
		return nil, err
	}

	_ = u.articles.IncrementViews(article.ID)

	return article, nil
}

type UpdateArticleInput struct {
	ID            uint64
	Title         string
	Slug          string
	Content       string
	PreviewText   string
	CoverImageURL string
	Status        models.ContentStatus
}

func (u *ArticleUsecase) Update(input UpdateArticleInput) (*models.Article, error) {
	article, err := u.articles.GetByID(input.ID)
	if err != nil {
		return nil, err
	}

	if input.Title == "" {
		return nil, errors.New("article title is required")
	}

	if input.Slug == "" {
		return nil, errors.New("article slug is required")
	}

	if input.Content == "" {
		return nil, errors.New("article content is required")
	}

	article.Title = input.Title
	article.Slug = input.Slug
	article.Content = input.Content
	article.PreviewText = input.PreviewText
	article.CoverImageURL = input.CoverImageURL
	article.Status = input.Status

	if input.Status == models.ContentStatusPublished && article.PublishedAt == nil {
		now := time.Now()
		article.PublishedAt = &now
	}

	if err := u.articles.Update(article); err != nil {
		return nil, err
	}

	return article, nil
}

func (u *ArticleUsecase) Delete(id uint64) error {
	return u.articles.Delete(id)
}
