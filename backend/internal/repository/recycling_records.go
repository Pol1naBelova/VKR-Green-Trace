package repository

import (
	"errors"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type RecyclingRecordRepository struct {
	db *gorm.DB
}

func NewRecyclingRecordRepository(db *gorm.DB) *RecyclingRecordRepository {
	return &RecyclingRecordRepository{db: db}
}

type RecyclingRecordFilter struct {
	UserID uint64
	Limit  int
	Offset int
}

func (r *RecyclingRecordRepository) Create(record *models.RecyclingRecord) error {
	return r.db.Create(record).Error
}

func (r *RecyclingRecordRepository) List(filter RecyclingRecordFilter) ([]models.RecyclingRecord, error) {
	var records []models.RecyclingRecord

	query := r.db.
		Model(&models.RecyclingRecord{}).
		Preload("WasteType").
		Preload("Point").
		Order("recorded_at DESC, id DESC")

	if filter.UserID != 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	if err := query.Find(&records).Error; err != nil {
		return nil, err
	}

	return records, nil
}

func (r *RecyclingRecordRepository) DeleteForUser(id uint64, userID uint64) error {
	result := r.db.Delete(
		&models.RecyclingRecord{},
		"id = ? AND user_id = ?",
		id,
		userID,
	)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("recycling record not found")
	}

	return nil
}

func (r *RecyclingRecordRepository) ListEffectFactors() ([]models.WasteEffectFactor, error) {
	var factors []models.WasteEffectFactor

	if err := r.db.Find(&factors).Error; err != nil {
		return nil, err
	}

	return factors, nil
}
