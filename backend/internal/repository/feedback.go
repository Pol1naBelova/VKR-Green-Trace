package repository

import (
	"errors"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type FeedbackRepository struct {
	db *gorm.DB
}

func NewFeedbackRepository(db *gorm.DB) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

type FeedbackFilter struct {
	Status *models.FeedbackStatus
	Limit  int
	Offset int
}

func (r *FeedbackRepository) Create(feedback *models.FeedbackRequest) error {
	return r.db.Create(feedback).Error
}

func (r *FeedbackRepository) List(filter FeedbackFilter) ([]models.FeedbackRequest, error) {
	var feedbacks []models.FeedbackRequest

	query := r.db.
		Model(&models.FeedbackRequest{}).
		Preload("User").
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

	if err := query.Find(&feedbacks).Error; err != nil {
		return nil, err
	}

	return feedbacks, nil
}

func (r *FeedbackRepository) GetByID(id uint64) (*models.FeedbackRequest, error) {
	var feedback models.FeedbackRequest

	err := r.db.
		Preload("User").
		First(&feedback, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &feedback, nil
}

func (r *FeedbackRepository) Update(feedback *models.FeedbackRequest) error {
	return r.db.Save(feedback).Error
}

func (r *FeedbackRepository) Delete(id uint64) error {
	result := r.db.Delete(&models.FeedbackRequest{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("feedback request not found")
	}

	return nil
}
