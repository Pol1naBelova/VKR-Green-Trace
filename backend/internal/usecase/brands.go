package usecase

import (
	"errors"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type BrandUsecase struct {
	brands *repository.BrandRepository
}

func NewBrandUsecase(brands *repository.BrandRepository) *BrandUsecase {
	return &BrandUsecase{brands: brands}
}

type CreateBrandInput struct {
	Name           string
	CategoryID     *uint64
	Description    string
	EcoPolicy      string
	Certifications string
	Website        string
	LogoURL        string
	Status         models.ContentStatus
}

type UpdateBrandInput struct {
	ID             uint64
	Name           string
	CategoryID     *uint64
	Description    string
	EcoPolicy      string
	Certifications string
	Website        string
	LogoURL        string
	Status         models.ContentStatus
}

func (u *BrandUsecase) Create(input CreateBrandInput) (*models.EcoBrand, error) {
	if input.Name == "" {
		return nil, errors.New("brand name is required")
	}

	if input.Status == "" {
		input.Status = models.ContentStatusPublished
	}

	brand := &models.EcoBrand{
		Name:           input.Name,
		CategoryID:     input.CategoryID,
		Description:    input.Description,
		EcoPolicy:      input.EcoPolicy,
		Certifications: input.Certifications,
		Website:        input.Website,
		LogoURL:        input.LogoURL,
		Status:         input.Status,
	}

	if err := u.brands.Create(brand); err != nil {
		return nil, err
	}

	return brand, nil
}

func (u *BrandUsecase) List(filter repository.BrandFilter) ([]models.EcoBrand, error) {
	return u.brands.List(filter)
}

func (u *BrandUsecase) GetByID(id uint64) (*models.EcoBrand, error) {
	return u.brands.GetByID(id)
}

func (u *BrandUsecase) Update(input UpdateBrandInput) (*models.EcoBrand, error) {
	brand, err := u.brands.GetByID(input.ID)
	if err != nil {
		return nil, err
	}

	if input.Name == "" {
		return nil, errors.New("brand name is required")
	}

	if input.Status == "" {
		input.Status = models.ContentStatusPublished
	}

	brand.Name = input.Name
	brand.CategoryID = input.CategoryID
	brand.Description = input.Description
	brand.EcoPolicy = input.EcoPolicy
	brand.Certifications = input.Certifications
	brand.Website = input.Website
	brand.LogoURL = input.LogoURL
	brand.Status = input.Status

	if err := u.brands.Update(brand); err != nil {
		return nil, err
	}

	return brand, nil
}

func (u *BrandUsecase) Delete(id uint64) error {
	return u.brands.Delete(id)
}
