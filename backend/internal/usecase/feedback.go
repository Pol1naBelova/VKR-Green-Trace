package usecase

import (
	"errors"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type FeedbackUsecase struct {
	feedback *repository.FeedbackRepository
}

func NewFeedbackUsecase(feedback *repository.FeedbackRepository) *FeedbackUsecase {
	return &FeedbackUsecase{feedback: feedback}
}

type CreateFeedbackInput struct {
	UserID  *uint64
	Name    string
	Email   string
	Message string
}

type UpdateFeedbackInput struct {
	ID               uint64
	Status           models.FeedbackStatus
	ModeratorComment string
}

func (u *FeedbackUsecase) Create(input CreateFeedbackInput) (*models.FeedbackRequest, error) {
	if input.Name == "" {
		return nil, errors.New("name is required")
	}

	if input.Message == "" {
		return nil, errors.New("message is required")
	}

	feedback := &models.FeedbackRequest{
		UserID:  input.UserID,
		Name:    input.Name,
		Email:   input.Email,
		Message: input.Message,
		Status:  models.FeedbackStatusNew,
	}

	if err := u.feedback.Create(feedback); err != nil {
		return nil, err
	}

	return feedback, nil
}

func (u *FeedbackUsecase) List(filter repository.FeedbackFilter) ([]models.FeedbackRequest, error) {
	return u.feedback.List(filter)
}

func (u *FeedbackUsecase) GetByID(id uint64) (*models.FeedbackRequest, error) {
	return u.feedback.GetByID(id)
}

func (u *FeedbackUsecase) Update(input UpdateFeedbackInput) (*models.FeedbackRequest, error) {
	feedback, err := u.feedback.GetByID(input.ID)
	if err != nil {
		return nil, err
	}

	if input.Status == "" {
		input.Status = models.FeedbackStatusNew
	}

	feedback.Status = input.Status
	feedback.ModeratorComment = input.ModeratorComment

	if err := u.feedback.Update(feedback); err != nil {
		return nil, err
	}

	return feedback, nil
}

func (u *FeedbackUsecase) Delete(id uint64) error {
	return u.feedback.Delete(id)
}
