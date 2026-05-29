package repository

import (
	"errors"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type BrandRepository struct {
	db *gorm.DB
}

func NewBrandRepository(db *gorm.DB) *BrandRepository {
	return &BrandRepository{db: db}
}

type BrandFilter struct {
	Status     *models.ContentStatus
	CategoryID *uint64
	Limit      int
	Offset     int
}

func (r *BrandRepository) Create(brand *models.EcoBrand) error {
	return r.db.Create(brand).Error
}

func (r *BrandRepository) GetByID(id uint64) (*models.EcoBrand, error) {
	var brand models.EcoBrand

	err := r.db.
		Preload("Category").
		First(&brand, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &brand, nil
}

func (r *BrandRepository) List(filter BrandFilter) ([]models.EcoBrand, error) {
	var brands []models.EcoBrand

	query := r.db.
		Model(&models.EcoBrand{}).
		Preload("Category").
		Order("created_at DESC")

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	if filter.CategoryID != nil {
		query = query.Where("category_id = ?", *filter.CategoryID)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	if err := query.Find(&brands).Error; err != nil {
		return nil, err
	}

	return brands, nil
}

func (r *BrandRepository) Update(brand *models.EcoBrand) error {
	return r.db.Save(brand).Error
}

func (r *BrandRepository) Delete(id uint64) error {
	result := r.db.Delete(&models.EcoBrand{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("brand not found")
	}

	return nil
}
