package usecase

import (
	"errors"

	"green-trace/internal/models"
	"green-trace/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	users *repository.UserRepository
}

func NewUserUsecase(users *repository.UserRepository) *UserUsecase {
	return &UserUsecase{users: users}
}

type RegisterUserInput struct {
	Email    string
	Password string
	Name     string
}

func (u *UserUsecase) Register(input RegisterUserInput) (*models.User, error) {
	if input.Email == "" {
		return nil, errors.New("email is required")
	}

	if input.Password == "" {
		return nil, errors.New("password is required")
	}

	exists, err := u.users.EmailExists(input.Email)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, errors.New("user with this email already exists")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:        input.Email,
		PasswordHash: string(passwordHash),
		Name:         input.Name,
		Role:         models.RoleUser,
	}

	if err := u.users.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

type LoginUserInput struct {
	Email    string
	Password string
}

func (u *UserUsecase) Login(input LoginUserInput) (*models.User, error) {
	user, err := u.users.GetByEmail(input.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(input.Password),
	); err != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}

func (u *UserUsecase) GetByID(id uint64) (*models.User, error) {
	return u.users.GetByID(id)
}

func (u *UserUsecase) LinkTelegram(userID uint64, telegramID int64) error {
	return u.users.UpdateTelegramID(userID, telegramID)
}

type UpdateProfileInput struct {
	UserID          uint64
	Name            string
	Email           string
	CurrentPassword string
	NewPassword     string
}

func (u *UserUsecase) UpdateProfile(input UpdateProfileInput) (*models.User, error) {
	user, err := u.users.GetByID(input.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if input.Name != "" {
		user.Name = input.Name
	}

	if input.Email != "" && input.Email != user.Email {
		exists, err := u.users.EmailExists(input.Email)
		if err != nil {
			return nil, err
		}

		if exists {
			return nil, errors.New("user with this email already exists")
		}

		user.Email = input.Email
	}

	if input.NewPassword != "" {
		if input.CurrentPassword == "" {
			return nil, errors.New("current password is required")
		}

		if err := bcrypt.CompareHashAndPassword(
			[]byte(user.PasswordHash),
			[]byte(input.CurrentPassword),
		); err != nil {
			return nil, errors.New("current password is incorrect")
		}

		passwordHash, err := bcrypt.GenerateFromPassword(
			[]byte(input.NewPassword),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return nil, err
		}

		user.PasswordHash = string(passwordHash)
	}

	if err := u.users.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}
