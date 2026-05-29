package repository

import (
	"errors"
	"time"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type PointRequestRepository struct {
	db *gorm.DB
}

func NewPointRequestRepository(db *gorm.DB) *PointRequestRepository {
	return &PointRequestRepository{db: db}
}

type PointRequestFilter struct {
	UserID uint64
	Status *models.RequestStatus
	Limit  int
	Offset int
}

func (r *PointRequestRepository) Create(request *models.PointRequest, wasteTypeIDs []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(request).Error; err != nil {
			return err
		}

		if len(wasteTypeIDs) == 0 {
			return nil
		}

		relations := make([]models.PointRequestWasteType, 0, len(wasteTypeIDs))
		for _, wasteTypeID := range wasteTypeIDs {
			relations = append(relations, models.PointRequestWasteType{
				RequestID:   request.ID,
				WasteTypeID: wasteTypeID,
			})
		}

		return tx.Create(&relations).Error
	})
}

func (r *PointRequestRepository) GetByID(id uint64) (*models.PointRequest, error) {
	var request models.PointRequest

	err := r.db.
		Preload("User").
		Preload("Moderator").
		Preload("Point").
		Preload("WasteTypes").
		First(&request, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &request, nil
}

func (r *PointRequestRepository) List(filter PointRequestFilter) ([]models.PointRequest, error) {
	var requests []models.PointRequest

	query := r.db.
		Model(&models.PointRequest{}).
		Preload("User").
		Preload("Moderator").
		Preload("WasteTypes")

	if filter.UserID != 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Order("created_at DESC").Find(&requests).Error
	if err != nil {
		return nil, err
	}

	return requests, nil
}

func (r *PointRequestRepository) Update(request *models.PointRequest, wasteTypeIDs []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(request).Error; err != nil {
			return err
		}

		if err := tx.Delete(&models.PointRequestWasteType{}, "request_id = ?", request.ID).Error; err != nil {
			return err
		}

		if len(wasteTypeIDs) == 0 {
			return nil
		}

		relations := make([]models.PointRequestWasteType, 0, len(wasteTypeIDs))
		for _, wasteTypeID := range wasteTypeIDs {
			relations = append(relations, models.PointRequestWasteType{
				RequestID:   request.ID,
				WasteTypeID: wasteTypeID,
			})
		}

		return tx.Create(&relations).Error
	})
}

func (r *PointRequestRepository) Approve(requestID uint64, moderatorID uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var request models.PointRequest

		if err := tx.
			Preload("WasteTypes").
			First(&request, "id = ?", requestID).Error; err != nil {
			return err
		}

		if request.Status != models.RequestStatusPending &&
			request.Status != models.RequestStatusNeedsRevision {
			return errors.New("request cannot be approved")
		}

		point := models.RecyclingPoint{
			Name:         request.Name,
			Address:      request.Address,
			Latitude:     request.Latitude,
			Longitude:    request.Longitude,
			WorkSchedule: request.WorkSchedule,
			Contacts:     request.Contacts,
			Description:  request.Description,
			Status:       models.PointStatusActive,
			CreatedBy:    &request.UserID,
		}

		if err := tx.Create(&point).Error; err != nil {
			return err
		}

		for _, wasteType := range request.WasteTypes {
			relation := models.PointWasteType{
				PointID:     point.ID,
				WasteTypeID: wasteType.ID,
			}

			if err := tx.Create(&relation).Error; err != nil {
				return err
			}
		}

		now := time.Now()

		return tx.Model(&models.PointRequest{}).
			Where("id = ?", requestID).
			Updates(map[string]interface{}{
				"status":       models.RequestStatusApproved,
				"moderator_id": moderatorID,
				"moderated_at": now,
				"point_id":     point.ID,
			}).Error
	})
}

func (r *PointRequestRepository) Reject(
	requestID uint64,
	moderatorID uint64,
	comment string,
) error {
	return r.updateModerationStatus(
		requestID,
		moderatorID,
		models.RequestStatusRejected,
		comment,
	)
}

func (r *PointRequestRepository) RequestRevision(
	requestID uint64,
	moderatorID uint64,
	comment string,
) error {
	return r.updateModerationStatus(
		requestID,
		moderatorID,
		models.RequestStatusNeedsRevision,
		comment,
	)
}

func (r *PointRequestRepository) updateModerationStatus(
	requestID uint64,
	moderatorID uint64,
	status models.RequestStatus,
	comment string,
) error {
	now := time.Now()

	result := r.db.Model(&models.PointRequest{}).
		Where("id = ?", requestID).
		Updates(map[string]interface{}{
			"status":            status,
			"moderator_id":      moderatorID,
			"moderator_comment": comment,
			"moderated_at":      now,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("point request not found")
	}

	return nil
}
