package handler

import (
	"encoding/json"
	"net/http"

	"green-trace/internal/middleware"
	"green-trace/internal/models"
	"green-trace/internal/repository"
	"green-trace/internal/usecase"
)

type eventRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	EventType   string   `json:"event_type"`
	Address     string   `json:"address"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
	StartTime   string   `json:"start_time"`
	EndTime     *string  `json:"end_time"`
	Organizer   string   `json:"organizer"`
	Status      string   `json:"status"`
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	var req eventRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	event, err := h.usecases.Events.Create(usecase.CreateEventInput{
		Title:       req.Title,
		Description: req.Description,
		EventType:   models.EventType(req.EventType),
		Address:     req.Address,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Organizer:   req.Organizer,
		Status:      models.EventStatus(req.Status),
		CreatedBy:   &userID,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, event)
}

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	filter := repository.EventFilter{
		Limit:  parseIntQuery(r, "limit", 50),
		Offset: parseIntQuery(r, "offset", 0),
	}

	statusParam := r.URL.Query().Get("status")
	if statusParam != "" {
		status := models.EventStatus(statusParam)
		filter.Status = &status
	}

	typeParam := r.URL.Query().Get("event_type")
	if typeParam != "" {
		eventType := models.EventType(typeParam)
		filter.Type = &eventType
	}

	events, err := h.usecases.Events.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}

	event, err := h.usecases.Events.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, event)
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}

	var req eventRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	event, err := h.usecases.Events.Update(usecase.UpdateEventInput{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		EventType:   models.EventType(req.EventType),
		Address:     req.Address,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Organizer:   req.Organizer,
		Status:      models.EventStatus(req.Status),
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, event)
}

func (h *Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}

	if err := h.usecases.Events.Delete(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
