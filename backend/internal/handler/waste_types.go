package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"green-trace/internal/usecase"

	"github.com/go-chi/chi/v5"
)

type wasteTypeRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

func (h *Handler) CreateWasteType(w http.ResponseWriter, r *http.Request) {
	var req wasteTypeRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	wasteType, err := h.usecases.WasteTypes.Create(usecase.CreateWasteTypeInput{
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, wasteType)
}

func (h *Handler) ListWasteTypes(w http.ResponseWriter, r *http.Request) {
	wasteTypes, err := h.usecases.WasteTypes.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, wasteTypes)
}

func (h *Handler) UpdateWasteType(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid waste type id")
		return
	}

	var req wasteTypeRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	wasteType, err := h.usecases.WasteTypes.Update(usecase.UpdateWasteTypeInput{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, wasteType)
}

func (h *Handler) DeleteWasteType(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid waste type id")
		return
	}

	if err := h.usecases.WasteTypes.Delete(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseIDParam(r *http.Request, name string) (uint64, error) {
	value := chi.URLParam(r, name)

	return strconv.ParseUint(value, 10, 64)
}
