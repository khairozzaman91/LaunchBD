package handler

import (
	"context"
	"net/http"
	"time"

	"launchbd/internal/service"
)

type CategoryHandler struct {
	Service *service.CategoryService
}

func NewCategoryHandler(s *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{Service: s}
}

func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	categories, err := h.Service.GetAll(ctx)
	if err != nil {
		ErrorJSON(w, http.StatusInternalServerError, "Failed to retrieve categories")
		return
	}

	JSONResponse(w, http.StatusOK, map[string]any{
		"data": categories,
	})
}
