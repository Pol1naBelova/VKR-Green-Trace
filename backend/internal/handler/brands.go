package handler

import (
	"encoding/json"
	"net/http"

	"green-trace/internal/models"
	"green-trace/internal/repository"
	"green-trace/internal/usecase"
	"green-trace/internal/utils"
)

type brandRequest struct {
	Name           string  `json:"name"`
	CategoryID     *uint64 `json:"category_id"`
	Description    string  `json:"description"`
	EcoPolicy      string  `json:"eco_policy"`
	Certifications string  `json:"certifications"`
	Website        string  `json:"website"`
	LogoURL        string  `json:"logo_url"`
	Status         string  `json:"status"`
}

func (h *Handler) CreateBrand(w http.ResponseWriter, r *http.Request) {
	var req brandRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	brand, err := h.usecases.Brands.Create(usecase.CreateBrandInput{
		Name:           req.Name,
		CategoryID:     req.CategoryID,
		Description:    req.Description,
		EcoPolicy:      req.EcoPolicy,
		Certifications: req.Certifications,
		Website:        req.Website,
		LogoURL:        req.LogoURL,
		Status:         models.ContentStatus(req.Status),
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, brand)
}

func (h *Handler) ListBrands(w http.ResponseWriter, r *http.Request) {
	filter := repository.BrandFilter{
		Limit:  parseIntQuery(r, "limit", 50),
		Offset: parseIntQuery(r, "offset", 0),
	}

	statusParam := r.URL.Query().Get("status")
	if statusParam != "" {
		status := models.ContentStatus(statusParam)
		filter.Status = &status
	} else {
		status := models.ContentStatusPublished
		filter.Status = &status
	}

	categoryIDParam := r.URL.Query().Get("category_id")
	if categoryIDParam != "" {
		categoryID, err := utils.ParseUintQuery(categoryIDParam)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid category_id")
			return
		}

		filter.CategoryID = &categoryID
	}

	brands, err := h.usecases.Brands.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, brands)
}

func (h *Handler) GetBrand(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid brand id")
		return
	}

	brand, err := h.usecases.Brands.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, brand)
}

func (h *Handler) UpdateBrand(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid brand id")
		return
	}

	var req brandRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	brand, err := h.usecases.Brands.Update(usecase.UpdateBrandInput{
		ID:             id,
		Name:           req.Name,
		CategoryID:     req.CategoryID,
		Description:    req.Description,
		EcoPolicy:      req.EcoPolicy,
		Certifications: req.Certifications,
		Website:        req.Website,
		LogoURL:        req.LogoURL,
		Status:         models.ContentStatus(req.Status),
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, brand)
}

func (h *Handler) DeleteBrand(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid brand id")
		return
	}

	if err := h.usecases.Brands.Delete(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
