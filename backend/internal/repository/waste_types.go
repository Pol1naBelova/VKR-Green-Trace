package repository

import (
	"errors"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type WasteTypeRepository struct {
	db *gorm.DB
}

func NewWasteTypeRepository(db *gorm.DB) *WasteTypeRepository {
	return &WasteTypeRepository{db: db}
}

func (r *WasteTypeRepository) Create(wasteType *models.WasteType) error {
	return r.db.Create(wasteType).Error
}

func (r *WasteTypeRepository) GetByID(id uint64) (*models.WasteType, error) {
	var wasteType models.WasteType

	err := r.db.First(&wasteType, "id = ?", id).Error
	if err != nil {
		return nil, err
	}

	return &wasteType, nil
}

func (r *WasteTypeRepository) List() ([]models.WasteType, error) {
	var wasteTypes []models.WasteType

	err := r.db.Order("name ASC").Find(&wasteTypes).Error
	if err != nil {
		return nil, err
	}

	return wasteTypes, nil
}

func (r *WasteTypeRepository) Update(wasteType *models.WasteType) error {
	return r.db.Save(wasteType).Error
}

func (r *WasteTypeRepository) Delete(id uint64) error {
	result := r.db.Delete(&models.WasteType{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("waste type not found")
	}

	return nil
}
