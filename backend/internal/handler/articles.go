package handler

import (
	"encoding/json"
	"net/http"

	"green-trace/internal/middleware"
	"green-trace/internal/models"
	"green-trace/internal/repository"
	"green-trace/internal/usecase"
)

type articleRequest struct {
	Title         string `json:"title"`
	Slug          string `json:"slug"`
	Content       string `json:"content"`
	PreviewText   string `json:"preview_text"`
	CoverImageURL string `json:"cover_image_url"`
	Status        string `json:"status"`
}

func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	var req articleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	status := models.ContentStatus(req.Status)
	if status == "" {
		status = models.ContentStatusDraft
	}

	article, err := h.usecases.Articles.Create(usecase.CreateArticleInput{
		Title:         req.Title,
		Slug:          req.Slug,
		Content:       req.Content,
		PreviewText:   req.PreviewText,
		CoverImageURL: req.CoverImageURL,
		Status:        status,
		AuthorID:      &userID,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, article)
}

func (h *Handler) ListArticles(w http.ResponseWriter, r *http.Request) {
	filter := repository.ArticleFilter{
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

	articles, err := h.usecases.Articles.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, articles)
}

func (h *Handler) GetArticle(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid article id")
		return
	}

	article, err := h.usecases.Articles.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, article)
}

func (h *Handler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid article id")
		return
	}

	var req articleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	status := models.ContentStatus(req.Status)
	if status == "" {
		status = models.ContentStatusDraft
	}

	article, err := h.usecases.Articles.Update(usecase.UpdateArticleInput{
		ID:            id,
		Title:         req.Title,
		Slug:          req.Slug,
		Content:       req.Content,
		PreviewText:   req.PreviewText,
		CoverImageURL: req.CoverImageURL,
		Status:        status,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, article)
}

func (h *Handler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid article id")
		return
	}

	if err := h.usecases.Articles.Delete(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
