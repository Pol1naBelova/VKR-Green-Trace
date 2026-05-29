package usecase

import (
	"errors"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type BrandCategoryUsecase struct {
	categories *repository.BrandCategoryRepository
}

func NewBrandCategoryUsecase(categories *repository.BrandCategoryRepository) *BrandCategoryUsecase {
	return &BrandCategoryUsecase{categories: categories}
}

type CreateBrandCategoryInput struct {
	Name        string
	Description string
}

func (u *BrandCategoryUsecase) Create(input CreateBrandCategoryInput) (*models.BrandCategory, error) {
	if input.Name == "" {
		return nil, errors.New("category name is required")
	}

	category := &models.BrandCategory{
		Name:        input.Name,
		Description: input.Description,
	}

	if err := u.categories.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (u *BrandCategoryUsecase) List() ([]models.BrandCategory, error) {
	return u.categories.List()
}

func (u *BrandCategoryUsecase) GetByID(id uint64) (*models.BrandCategory, error) {
	return u.categories.GetByID(id)
}

func (u *BrandCategoryUsecase) Delete(id uint64) error {
	return u.categories.Delete(id)
}
