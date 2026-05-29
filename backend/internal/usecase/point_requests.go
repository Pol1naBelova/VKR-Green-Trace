package usecase

import (
	"errors"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type PointRequestUsecase struct {
	requests *repository.PointRequestRepository
}

func NewPointRequestUsecase(requests *repository.PointRequestRepository) *PointRequestUsecase {
	return &PointRequestUsecase{requests: requests}
}

type CreatePointRequestInput struct {
	UserID       uint64
	RequestType  models.RequestType
	PointID      *uint64
	Name         string
	Address      string
	Latitude     float64
	Longitude    float64
	WorkSchedule string
	Contacts     string
	Description  string
	WasteTypeIDs []uint64
}

func (u *PointRequestUsecase) Create(input CreatePointRequestInput) (*models.PointRequest, error) {
	if input.UserID == 0 {
		return nil, errors.New("user id is required")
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

	if input.RequestType == "" {
		input.RequestType = models.RequestTypeCreate
	}

	request := &models.PointRequest{
		UserID:       input.UserID,
		RequestType:  input.RequestType,
		PointID:      input.PointID,
		Name:         input.Name,
		Address:      input.Address,
		Latitude:     input.Latitude,
		Longitude:    input.Longitude,
		WorkSchedule: input.WorkSchedule,
		Contacts:     input.Contacts,
		Description:  input.Description,
		Status:       models.RequestStatusPending,
	}

	if err := u.requests.Create(request, input.WasteTypeIDs); err != nil {
		return nil, err
	}

	return request, nil
}

func (u *PointRequestUsecase) GetByID(id uint64) (*models.PointRequest, error) {
	return u.requests.GetByID(id)
}

func (u *PointRequestUsecase) List(filter repository.PointRequestFilter) ([]models.PointRequest, error) {
	return u.requests.List(filter)
}

type UpdatePointRequestInput struct {
	ID           uint64
	UserID       uint64
	Name         string
	Address      string
	Latitude     float64
	Longitude    float64
	WorkSchedule string
	Contacts     string
	Description  string
	WasteTypeIDs []uint64
}

func (u *PointRequestUsecase) Update(input UpdatePointRequestInput) (*models.PointRequest, error) {
	request, err := u.requests.GetByID(input.ID)
	if err != nil {
		return nil, err
	}

	if request.UserID != input.UserID {
		return nil, errors.New("you cannot edit this request")
	}

	if request.Status != models.RequestStatusNeedsRevision &&
		request.Status != models.RequestStatusPending {
		return nil, errors.New("request cannot be edited")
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

	request.Name = input.Name
	request.Address = input.Address
	request.Latitude = input.Latitude
	request.Longitude = input.Longitude
	request.WorkSchedule = input.WorkSchedule
	request.Contacts = input.Contacts
	request.Description = input.Description
	request.Status = models.RequestStatusPending
	request.ModeratorComment = ""

	if err := u.requests.Update(request, input.WasteTypeIDs); err != nil {
		return nil, err
	}

	return request, nil
}

func (u *PointRequestUsecase) Approve(requestID uint64, moderatorID uint64) error {
	if moderatorID == 0 {
		return errors.New("moderator id is required")
	}

	return u.requests.Approve(requestID, moderatorID)
}

func (u *PointRequestUsecase) Reject(requestID uint64, moderatorID uint64, comment string) error {
	if moderatorID == 0 {
		return errors.New("moderator id is required")
	}

	if comment == "" {
		return errors.New("moderator comment is required")
	}

	return u.requests.Reject(requestID, moderatorID, comment)
}

func (u *PointRequestUsecase) RequestRevision(requestID uint64, moderatorID uint64, comment string) error {
	if moderatorID == 0 {
		return errors.New("moderator id is required")
	}

	if comment == "" {
		return errors.New("moderator comment is required")
	}

	return u.requests.RequestRevision(requestID, moderatorID, comment)
}
