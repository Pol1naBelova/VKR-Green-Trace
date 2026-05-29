package usecase

import (
	"errors"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type RecyclingPointUsecase struct {
	points *repository.RecyclingPointRepository
}

func NewRecyclingPointUsecase(points *repository.RecyclingPointRepository) *RecyclingPointUsecase {
	return &RecyclingPointUsecase{points: points}
}

type CreateRecyclingPointInput struct {
	Name         string
	Address      string
	Latitude     float64
	Longitude    float64
	WorkSchedule string
	Contacts     string
	Description  string
	CreatedBy    *uint64
	WasteTypeIDs []uint64
}

func (u *RecyclingPointUsecase) Create(input CreateRecyclingPointInput) (*models.RecyclingPoint, error) {
	if input.Name == "" {
		return nil, errors.New("point name is required")
	}

	if input.Address == "" {
		return nil, errors.New("point address is required")
	}

	if len(input.WasteTypeIDs) == 0 {
		return nil, errors.New("at least one waste type is required")
	}

	point := &models.RecyclingPoint{
		Name:         input.Name,
		Address:      input.Address,
		Latitude:     input.Latitude,
		Longitude:    input.Longitude,
		WorkSchedule: input.WorkSchedule,
		Contacts:     input.Contacts,
		Description:  input.Description,
		Status:       models.PointStatusActive,
		CreatedBy:    input.CreatedBy,
	}

	if err := u.points.Create(point, input.WasteTypeIDs); err != nil {
		return nil, err
	}

	return point, nil
}

func (u *RecyclingPointUsecase) GetByID(id uint64) (*models.RecyclingPoint, error) {
	return u.points.GetByID(id)
}

func (u *RecyclingPointUsecase) List(filter repository.RecyclingPointFilter) ([]models.RecyclingPoint, error) {
	return u.points.List(filter)
}

type UpdateRecyclingPointInput struct {
	ID           uint64
	Name         string
	Address      string
	Latitude     float64
	Longitude    float64
	WorkSchedule string
	Contacts     string
	Description  string
	Status       models.PointStatus
	WasteTypeIDs []uint64
}

func (u *RecyclingPointUsecase) Update(input UpdateRecyclingPointInput) (*models.RecyclingPoint, error) {
	point, err := u.points.GetByID(input.ID)
	if err != nil {
		return nil, err
	}

	if input.Name == "" {
		return nil, errors.New("point name is required")
	}

	if input.Address == "" {
		return nil, errors.New("point address is required")
	}

	if len(input.WasteTypeIDs) == 0 {
		return nil, errors.New("at least one waste type is required")
	}

	point.Name = input.Name
	point.Address = input.Address
	point.Latitude = input.Latitude
	point.Longitude = input.Longitude
	point.WorkSchedule = input.WorkSchedule
	point.Contacts = input.Contacts
	point.Description = input.Description
	point.Status = input.Status

	if err := u.points.Update(point, input.WasteTypeIDs); err != nil {
		return nil, err
	}

	return point, nil
}

func (u *RecyclingPointUsecase) SetStatus(id uint64, status models.PointStatus) error {
	return u.points.SetStatus(id, status)
}

func (u *RecyclingPointUsecase) Delete(id uint64) error {
	return u.points.Delete(id)
}
