package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"green-trace/internal/middleware"
	"green-trace/internal/usecase"
)

type recyclingRecordRequest struct {
	WasteTypeID uint64     `json:"waste_type_id"`
	PointID     *uint64    `json:"point_id"`
	WeightKg    float64    `json:"weight_kg"`
	RecordedAt  *time.Time `json:"recorded_at"`
	Comment     string     `json:"comment"`
}

func (h *Handler) CreateRecyclingRecord(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	var req recyclingRecordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var recordedAt time.Time
	if req.RecordedAt != nil {
		recordedAt = *req.RecordedAt
	}

	record, err := h.usecases.RecyclingRecords.Create(usecase.CreateRecyclingRecordInput{
		UserID:      userID,
		WasteTypeID: req.WasteTypeID,
		PointID:     req.PointID,
		WeightKg:    req.WeightKg,
		RecordedAt:  recordedAt,
		Comment:     req.Comment,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, record)
}

func (h *Handler) ListMyRecyclingRecords(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	records, err := h.usecases.RecyclingRecords.ListMine(
		userID,
		parseIntQuery(r, "limit", 50),
		parseIntQuery(r, "offset", 0),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, records)
}

func (h *Handler) GetMyRecyclingStats(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	stats, err := h.usecases.RecyclingRecords.Stats(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

func (h *Handler) GetMyRecommendations(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	recommendations, err := h.usecases.RecyclingRecords.Recommendations(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, recommendations)
}

func (h *Handler) DeleteRecyclingRecord(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid recycling record id")
		return
	}

	if err := h.usecases.RecyclingRecords.DeleteMine(id, userID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
