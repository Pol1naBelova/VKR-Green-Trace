package handler

import (
	config "green-trace/internal/configs"
	"green-trace/internal/usecase"
)

type Handler struct {
	usecases *usecase.Usecase
	cfg      *config.Config
}

func New(usecases *usecase.Usecase, cfg *config.Config) *Handler {
	return &Handler{
		usecases: usecases,
		cfg:      cfg,
	}
}
