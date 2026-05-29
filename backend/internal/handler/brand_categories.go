package handler

import (
	"encoding/json"
	"net/http"

	"green-trace/internal/usecase"
)

type brandCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *Handler) CreateBrandCategory(w http.ResponseWriter, r *http.Request) {
	var req brandCategoryRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	category, err := h.usecases.BrandCategories.Create(usecase.CreateBrandCategoryInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, category)
}

func (h *Handler) ListBrandCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.usecases.BrandCategories.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, categories)
}

func (h *Handler) DeleteBrandCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid category id")
		return
	}

	if err := h.usecases.BrandCategories.Delete(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
