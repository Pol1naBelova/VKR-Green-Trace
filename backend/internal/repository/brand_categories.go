package repository

import (
	"errors"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type BrandCategoryRepository struct {
	db *gorm.DB
}

func NewBrandCategoryRepository(db *gorm.DB) *BrandCategoryRepository {
	return &BrandCategoryRepository{db: db}
}

func (r *BrandCategoryRepository) Create(category *models.BrandCategory) error {
	return r.db.Create(category).Error
}

func (r *BrandCategoryRepository) GetByID(id uint64) (*models.BrandCategory, error) {
	var category models.BrandCategory

	err := r.db.First(&category, "id = ?", id).Error
	if err != nil {
		return nil, err
	}

	return &category, nil
}

func (r *BrandCategoryRepository) List() ([]models.BrandCategory, error) {
	var categories []models.BrandCategory

	err := r.db.Order("name ASC").Find(&categories).Error
	if err != nil {
		return nil, err
	}

	return categories, nil
}

func (r *BrandCategoryRepository) Delete(id uint64) error {
	result := r.db.Delete(&models.BrandCategory{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("brand category not found")
	}

	return nil
}
