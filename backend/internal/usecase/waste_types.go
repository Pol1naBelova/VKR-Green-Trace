package usecase

import (
	"errors"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type WasteTypeUsecase struct {
	wasteTypes *repository.WasteTypeRepository
}

func NewWasteTypeUsecase(wasteTypes *repository.WasteTypeRepository) *WasteTypeUsecase {
	return &WasteTypeUsecase{wasteTypes: wasteTypes}
}

type CreateWasteTypeInput struct {
	Name        string
	Description string
	Icon        string
}

func (u *WasteTypeUsecase) Create(input CreateWasteTypeInput) (*models.WasteType, error) {
	if input.Name == "" {
		return nil, errors.New("waste type name is required")
	}

	wasteType := &models.WasteType{
		Name:        input.Name,
		Description: input.Description,
		Icon:        input.Icon,
	}

	if err := u.wasteTypes.Create(wasteType); err != nil {
		return nil, err
	}

	return wasteType, nil
}

func (u *WasteTypeUsecase) List() ([]models.WasteType, error) {
	return u.wasteTypes.List()
}

func (u *WasteTypeUsecase) GetByID(id uint64) (*models.WasteType, error) {
	return u.wasteTypes.GetByID(id)
}

type UpdateWasteTypeInput struct {
	ID          uint64
	Name        string
	Description string
	Icon        string
}

func (u *WasteTypeUsecase) Update(input UpdateWasteTypeInput) (*models.WasteType, error) {
	wasteType, err := u.wasteTypes.GetByID(input.ID)
	if err != nil {
		return nil, err
	}

	if input.Name == "" {
		return nil, errors.New("waste type name is required")
	}

	wasteType.Name = input.Name
	wasteType.Description = input.Description
	wasteType.Icon = input.Icon

	if err := u.wasteTypes.Update(wasteType); err != nil {
		return nil, err
	}

	return wasteType, nil
}

func (u *WasteTypeUsecase) Delete(id uint64) error {
	return u.wasteTypes.Delete(id)
}
