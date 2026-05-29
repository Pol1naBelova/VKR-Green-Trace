package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"green-trace/internal/models"
	"green-trace/internal/repository"
	"green-trace/internal/usecase"
)

type recyclingPointRequest struct {
	Name         string   `json:"name"`
	Address      string   `json:"address"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	WorkSchedule string   `json:"work_schedule"`
	Contacts     string   `json:"contacts"`
	Description  string   `json:"description"`
	Status       string   `json:"status"`
	WasteTypeIDs []uint64 `json:"waste_type_ids"`
}

func (h *Handler) CreateRecyclingPoint(w http.ResponseWriter, r *http.Request) {
	var req recyclingPointRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	point, err := h.usecases.RecyclingPoints.Create(usecase.CreateRecyclingPointInput{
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

	writeJSON(w, http.StatusCreated, point)
}

func (h *Handler) GetRecyclingPoint(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid point id")
		return
	}

	point, err := h.usecases.RecyclingPoints.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, point)
}

func (h *Handler) ListRecyclingPoints(w http.ResponseWriter, r *http.Request) {
	filter := repository.RecyclingPointFilter{}

	status := r.URL.Query().Get("status")
	if status != "" {
		pointStatus := models.PointStatus(status)
		filter.Status = &pointStatus
	}

	wasteTypeIDsParam := r.URL.Query().Get("waste_type_ids")
	if wasteTypeIDsParam != "" {
		ids, err := parseUintList(wasteTypeIDsParam)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid waste_type_ids")
			return
		}

		filter.WasteTypeIDs = ids
	}

	if lat := r.URL.Query().Get("latitude"); lat != "" {
		value, err := strconv.ParseFloat(lat, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid latitude")
			return
		}

		filter.Latitude = &value
	}

	if lon := r.URL.Query().Get("longitude"); lon != "" {
		value, err := strconv.ParseFloat(lon, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid longitude")
			return
		}

		filter.Longitude = &value
	}

	if radius := r.URL.Query().Get("radius_km"); radius != "" {
		value, err := strconv.ParseFloat(radius, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid radius_km")
			return
		}

		filter.RadiusKm = &value
	}

	filter.Limit = parseIntQuery(r, "limit", 50)
	filter.Offset = parseIntQuery(r, "offset", 0)

	points, err := h.usecases.RecyclingPoints.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, points)
}

func (h *Handler) UpdateRecyclingPoint(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid point id")
		return
	}

	var req recyclingPointRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	status := models.PointStatus(req.Status)
	if status == "" {
		status = models.PointStatusActive
	}

	point, err := h.usecases.RecyclingPoints.Update(usecase.UpdateRecyclingPointInput{
		ID:           id,
		Name:         req.Name,
		Address:      req.Address,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		WorkSchedule: req.WorkSchedule,
		Contacts:     req.Contacts,
		Description:  req.Description,
		Status:       status,
		WasteTypeIDs: req.WasteTypeIDs,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, point)
}

func (h *Handler) DeleteRecyclingPoint(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid point id")
		return
	}

	if err := h.usecases.RecyclingPoints.Delete(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseUintList(value string) ([]uint64, error) {
	parts := strings.Split(value, ",")
	result := make([]uint64, 0, len(parts))

	for _, part := range parts {
		id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
		if err != nil {
			return nil, err
		}

		result = append(result, id)
	}

	return result, nil
}

func parseIntQuery(r *http.Request, name string, defaultValue int) int {
	value := r.URL.Query().Get(name)
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return parsed
}
