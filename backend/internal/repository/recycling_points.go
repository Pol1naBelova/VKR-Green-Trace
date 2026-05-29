package repository

import (
	"errors"
	"math"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type RecyclingPointRepository struct {
	db *gorm.DB
}

func NewRecyclingPointRepository(db *gorm.DB) *RecyclingPointRepository {
	return &RecyclingPointRepository{db: db}
}

type RecyclingPointFilter struct {
	WasteTypeIDs []uint64
	Status       *models.PointStatus
	Latitude     *float64
	Longitude    *float64
	RadiusKm     *float64
	Limit        int
	Offset       int
}

func (r *RecyclingPointRepository) Create(point *models.RecyclingPoint, wasteTypeIDs []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(point).Error; err != nil {
			return err
		}

		if len(wasteTypeIDs) == 0 {
			return nil
		}

		relations := make([]models.PointWasteType, 0, len(wasteTypeIDs))
		for _, wasteTypeID := range wasteTypeIDs {
			relations = append(relations, models.PointWasteType{
				PointID:     point.ID,
				WasteTypeID: wasteTypeID,
			})
		}

		return tx.Create(&relations).Error
	})
}

func (r *RecyclingPointRepository) GetByID(id uint64) (*models.RecyclingPoint, error) {
	var point models.RecyclingPoint

	err := r.db.
		Preload("WasteTypes").
		Preload("Creator").
		First(&point, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &point, nil
}

func (r *RecyclingPointRepository) List(filter RecyclingPointFilter) ([]models.RecyclingPoint, error) {
	var points []models.RecyclingPoint

	query := r.db.
		Model(&models.RecyclingPoint{}).
		Preload("WasteTypes").
		Preload("Creator")

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	if len(filter.WasteTypeIDs) > 0 {
		query = query.
			Joins("JOIN point_waste_types ON point_waste_types.point_id = recycling_points.id").
			Where("point_waste_types.waste_type_id IN ?", filter.WasteTypeIDs).
			Group("recycling_points.id")
	}

	if filter.Latitude != nil && filter.Longitude != nil && filter.RadiusKm != nil {
		lat := *filter.Latitude
		lon := *filter.Longitude
		radius := *filter.RadiusKm

		latDelta := radius / 111.0
		lonDelta := radius / (111.0 * math.Cos(lat*math.Pi/180.0))

		query = query.Where(
			"latitude BETWEEN ? AND ? AND longitude BETWEEN ? AND ?",
			lat-latDelta,
			lat+latDelta,
			lon-lonDelta,
			lon+lonDelta,
		)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Order("created_at DESC").Find(&points).Error
	if err != nil {
		return nil, err
	}

	return points, nil
}

func (r *RecyclingPointRepository) Update(point *models.RecyclingPoint, wasteTypeIDs []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(point).Error; err != nil {
			return err
		}

		if err := tx.Delete(&models.PointWasteType{}, "point_id = ?", point.ID).Error; err != nil {
			return err
		}

		if len(wasteTypeIDs) == 0 {
			return nil
		}

		relations := make([]models.PointWasteType, 0, len(wasteTypeIDs))
		for _, wasteTypeID := range wasteTypeIDs {
			relations = append(relations, models.PointWasteType{
				PointID:     point.ID,
				WasteTypeID: wasteTypeID,
			})
		}

		return tx.Create(&relations).Error
	})
}

func (r *RecyclingPointRepository) SetStatus(id uint64, status models.PointStatus) error {
	result := r.db.Model(&models.RecyclingPoint{}).
		Where("id = ?", id).
		Update("status", status)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("recycling point not found")
	}

	return nil
}

func (r *RecyclingPointRepository) Delete(id uint64) error {
	result := r.db.Delete(&models.RecyclingPoint{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("recycling point not found")
	}

	return nil
}
