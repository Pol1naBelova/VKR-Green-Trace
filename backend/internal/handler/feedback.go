package handler

import (
	"encoding/json"
	"net/http"

	"green-trace/internal/models"
	"green-trace/internal/repository"
	"green-trace/internal/usecase"
)

type createFeedbackRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

type updateFeedbackRequest struct {
	Status           string `json:"status"`
	ModeratorComment string `json:"moderator_comment"`
}

func (h *Handler) CreateFeedback(w http.ResponseWriter, r *http.Request) {
	var req createFeedbackRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var userID *uint64

	feedback, err := h.usecases.Feedback.Create(usecase.CreateFeedbackInput{
		UserID:  userID,
		Name:    req.Name,
		Email:   req.Email,
		Message: req.Message,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, feedback)
}

func (h *Handler) ListFeedback(w http.ResponseWriter, r *http.Request) {
	filter := repository.FeedbackFilter{
		Limit:  parseIntQuery(r, "limit", 50),
		Offset: parseIntQuery(r, "offset", 0),
	}

	statusParam := r.URL.Query().Get("status")
	if statusParam != "" {
		status := models.FeedbackStatus(statusParam)
		filter.Status = &status
	}

	feedbacks, err := h.usecases.Feedback.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, feedbacks)
}

func (h *Handler) GetFeedback(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feedback id")
		return
	}

	feedback, err := h.usecases.Feedback.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, feedback)
}

func (h *Handler) UpdateFeedback(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feedback id")
		return
	}

	var req updateFeedbackRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	feedback, err := h.usecases.Feedback.Update(usecase.UpdateFeedbackInput{
		ID:               id,
		Status:           models.FeedbackStatus(req.Status),
		ModeratorComment: req.ModeratorComment,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, feedback)
}

func (h *Handler) DeleteFeedback(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feedback id")
		return
	}

	if err := h.usecases.Feedback.Delete(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
