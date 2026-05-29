package repository

import (
	"errors"

	"green-trace/internal/models"

	"gorm.io/gorm"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

type EventFilter struct {
	Status *models.EventStatus
	Type   *models.EventType
	Limit  int
	Offset int
}

func (r *EventRepository) Create(event *models.Event) error {
	return r.db.Create(event).Error
}

func (r *EventRepository) GetByID(id uint64) (*models.Event, error) {
	var event models.Event

	err := r.db.
		Preload("Creator").
		First(&event, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (r *EventRepository) List(filter EventFilter) ([]models.Event, error) {
	var events []models.Event

	query := r.db.
		Model(&models.Event{}).
		Preload("Creator").
		Order("start_time ASC")

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	if filter.Type != nil {
		query = query.Where("event_type = ?", *filter.Type)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	if err := query.Find(&events).Error; err != nil {
		return nil, err
	}

	return events, nil
}

func (r *EventRepository) Update(event *models.Event) error {
	return r.db.Save(event).Error
}

func (r *EventRepository) Delete(id uint64) error {
	result := r.db.Delete(&models.Event{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("event not found")
	}

	return nil
}
