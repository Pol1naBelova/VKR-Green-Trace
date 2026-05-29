package handler

import (
	"encoding/json"
	"net/http"

	"green-trace/internal/middleware"
	"green-trace/internal/models"
	"green-trace/internal/repository"
	"green-trace/internal/usecase"
)

type pointRequestBody struct {
	RequestType  string   `json:"request_type"`
	PointID      *uint64  `json:"point_id"`
	Name         string   `json:"name"`
	Address      string   `json:"address"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	WorkSchedule string   `json:"work_schedule"`
	Contacts     string   `json:"contacts"`
	Description  string   `json:"description"`
	WasteTypeIDs []uint64 `json:"waste_type_ids"`
}

type moderationRequestBody struct {
	Comment string `json:"comment"`
}

func (h *Handler) CreatePointRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	var req pointRequestBody

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	requestType := models.RequestType(req.RequestType)
	if requestType == "" {
		requestType = models.RequestTypeCreate
	}

	request, err := h.usecases.PointRequests.Create(usecase.CreatePointRequestInput{
		UserID:       userID,
		RequestType:  requestType,
		PointID:      req.PointID,
		Name:         req.Name,
		Address:      req.Address,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		WorkSchedule: req.WorkSchedule,
		Contacts:     req.Contacts,
		Description:  req.Description,
		WasteTypeIDs: req.WasteTypeIDs,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, request)
}

func (h *Handler) ListPointRequests(w http.ResponseWriter, r *http.Request) {
	filter := repository.PointRequestFilter{}

	status := r.URL.Query().Get("status")
	if status != "" {
		requestStatus := models.RequestStatus(status)
		filter.Status = &requestStatus
	}

	filter.Limit = parseIntQuery(r, "limit", 50)
	filter.Offset = parseIntQuery(r, "offset", 0)

	requests, err := h.usecases.PointRequests.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, requests)
}

func (h *Handler) ListMyPointRequests(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	filter := repository.PointRequestFilter{
		UserID: userID,
		Limit:  parseIntQuery(r, "limit", 50),
		Offset: parseIntQuery(r, "offset", 0),
	}

	requests, err := h.usecases.PointRequests.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, requests)
}

func (h *Handler) GetPointRequest(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	request, err := h.usecases.PointRequests.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, request)
}

func (h *Handler) UpdatePointRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var req pointRequestBody

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	request, err := h.usecases.PointRequests.Update(usecase.UpdatePointRequestInput{
		ID:           id,
		UserID:       userID,
		Name:         req.Name,
		Address:      req.Address,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		WorkSchedule: req.WorkSchedule,
		Contacts:     req.Contacts,
		Description:  req.Description,
		WasteTypeIDs: req.WasteTypeIDs,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, request)
}

func (h *Handler) ApprovePointRequest(w http.ResponseWriter, r *http.Request) {
	moderatorID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "moderator not found in context")
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	if err := h.usecases.PointRequests.Approve(id, moderatorID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "approved",
	})
}

func (h *Handler) RejectPointRequest(w http.ResponseWriter, r *http.Request) {
	moderatorID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "moderator not found in context")
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var req moderationRequestBody

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.usecases.PointRequests.Reject(id, moderatorID, req.Comment); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "rejected",
	})
}

func (h *Handler) RequestPointRevision(w http.ResponseWriter, r *http.Request) {
	moderatorID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "moderator not found in context")
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var req moderationRequestBody

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.usecases.PointRequests.RequestRevision(id, moderatorID, req.Comment); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "needs_revision",
	})
}
