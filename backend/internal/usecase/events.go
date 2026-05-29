package usecase

import (
	"errors"
	"time"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type EventUsecase struct {
	events *repository.EventRepository
}

func NewEventUsecase(events *repository.EventRepository) *EventUsecase {
	return &EventUsecase{events: events}
}

type CreateEventInput struct {
	Title       string
	Description string
	EventType   models.EventType
	Address     string
	Latitude    *float64
	Longitude   *float64
	StartTime   string
	EndTime     *string
	Organizer   string
	Status      models.EventStatus
	CreatedBy   *uint64
}

type UpdateEventInput struct {
	ID          uint64
	Title       string
	Description string
	EventType   models.EventType
	Address     string
	Latitude    *float64
	Longitude   *float64
	StartTime   string
	EndTime     *string
	Organizer   string
	Status      models.EventStatus
}

func (u *EventUsecase) Create(input CreateEventInput) (*models.Event, error) {
	if input.Title == "" {
		return nil, errors.New("event title is required")
	}

	if input.StartTime == "" {
		return nil, errors.New("event start time is required")
	}

	startTime, err := parseTime(input.StartTime)
	if err != nil {
		return nil, errors.New("invalid start time")
	}

	var endTimePtr *time.Time
	if input.EndTime != nil && *input.EndTime != "" {
		endTime, err := parseTime(*input.EndTime)
		if err != nil {
			return nil, errors.New("invalid end time")
		}
		endTimePtr = &endTime
	}

	if input.EventType == "" {
		input.EventType = models.EventTypeOther
	}

	if input.Status == "" {
		input.Status = models.EventStatusUpcoming
	}

	event := &models.Event{
		Title:       input.Title,
		Description: input.Description,
		EventType:   input.EventType,
		Address:     input.Address,
		Latitude:    input.Latitude,
		Longitude:   input.Longitude,
		StartTime:   startTime,
		EndTime:     endTimePtr,
		Organizer:   input.Organizer,
		Status:      input.Status,
		CreatedBy:   input.CreatedBy,
	}

	if err := u.events.Create(event); err != nil {
		return nil, err
	}

	return event, nil
}

func (u *EventUsecase) List(filter repository.EventFilter) ([]models.Event, error) {
	return u.events.List(filter)
}

func (u *EventUsecase) GetByID(id uint64) (*models.Event, error) {
	return u.events.GetByID(id)
}

func (u *EventUsecase) Update(input UpdateEventInput) (*models.Event, error) {
	event, err := u.events.GetByID(input.ID)
	if err != nil {
		return nil, err
	}

	if input.Title == "" {
		return nil, errors.New("event title is required")
	}

	if input.StartTime == "" {
		return nil, errors.New("event start time is required")
	}

	startTime, err := parseTime(input.StartTime)
	if err != nil {
		return nil, errors.New("invalid start time")
	}

	var endTimePtr *time.Time
	if input.EndTime != nil && *input.EndTime != "" {
		endTime, err := parseTime(*input.EndTime)
		if err != nil {
			return nil, errors.New("invalid end time")
		}
		endTimePtr = &endTime
	}

	event.Title = input.Title
	event.Description = input.Description
	event.EventType = input.EventType
	event.Address = input.Address
	event.Latitude = input.Latitude
	event.Longitude = input.Longitude
	event.StartTime = startTime
	event.EndTime = endTimePtr
	event.Organizer = input.Organizer
	event.Status = input.Status

	if err := u.events.Update(event); err != nil {
		return nil, err
	}

	return event, nil
}

func (u *EventUsecase) Delete(id uint64) error {
	return u.events.Delete(id)
}

func parseTime(value string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}

	var lastErr error

	for _, format := range formats {
		parsed, err := time.Parse(format, value)
		if err == nil {
			return parsed, nil
		}

		lastErr = err
	}

	return time.Time{}, lastErr
}
