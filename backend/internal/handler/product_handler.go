package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"launchbd/internal/model"
	"launchbd/internal/service"
)

type ProductHandler struct {
	Service *service.ProductService
}

func NewProductHandler(s *service.ProductService) *ProductHandler {
	return &ProductHandler{Service: s}
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req model.CreateProductRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		ErrorJSON(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	// Reject multiple JSON values in one request
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		ErrorJSON(w, http.StatusBadRequest, "Request must contain only one JSON object")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	product, err := h.Service.Create(ctx, req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			ErrorJSON(w, http.StatusGatewayTimeout, "Request timed out")
			return
		}

		if strings.Contains(err.Error(), "required") ||
			strings.Contains(err.Error(), "invalid") ||
			strings.Contains(err.Error(), "too long") {
			ErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}

		ErrorJSON(w, http.StatusConflict, "Product could not be created. Check duplicate slug and category.")
		return
	}

	JSONResponse(w, http.StatusCreated, map[string]any{
		"message": "Product submitted successfully",
		"data":    product,
	})
}

func (h *ProductHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	if slug == "" {
		ErrorJSON(w, http.StatusBadRequest, "Product slug is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	product, err := h.Service.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			ErrorJSON(w, http.StatusGatewayTimeout, "Request timed out")
			return
		}

		ErrorJSON(w, http.StatusNotFound, "Product not found")
		return
	}

	JSONResponse(w, http.StatusOK, map[string]any{
		"data": product,
	})
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, err := strconv.Atoi(query.Get("page"))
	if err != nil && query.Get("page") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid page")
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Get("limit") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid limit")
		return
	}

	categoryID, err := strconv.ParseInt(query.Get("category_id"), 10, 64)
	if err != nil && query.Get("category_id") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid category_id")
		return
	}

	sortBy := query.Get("sort")
	if sortBy == "" {
		sortBy = "popular"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	products, total, err := h.Service.List(
		ctx,
		page,
		limit,
		categoryID,
		sortBy,
	)
	if err != nil {
		ErrorJSON(w, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	JSONResponse(w, http.StatusOK, map[string]any{
		"data": products,
		"pagination": map[string]any{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func (h *ProductHandler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, err := strconv.Atoi(query.Get("page"))
	if err != nil && query.Get("page") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid page")
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Get("limit") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid limit")
		return
	}

	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 10
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	products, total, err := h.Service.List(
		ctx,
		page,
		limit,
		0,
		"popular",
	)
	if err != nil {
		ErrorJSON(w, http.StatusInternalServerError, "Failed to fetch leaderboard")
		return
	}

	JSONResponse(w, http.StatusOK, map[string]any{
		"data": products,
		"pagination": map[string]any{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func (h *ProductHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	searchTerm := query.Get("q")

	categoryID, err := strconv.ParseInt(query.Get("category_id"), 10, 64)
	if err != nil && query.Get("category_id") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid category_id")
		return
	}

	page, err := strconv.Atoi(query.Get("page"))
	if err != nil && query.Get("page") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid page")
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Get("limit") != "" {
		ErrorJSON(w, http.StatusBadRequest, "Invalid limit")
		return
	}

	sortBy := query.Get("sort")
	if sortBy == "" {
		sortBy = "popular"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	products, total, err := h.Service.Search(
		ctx,
		searchTerm,
		categoryID,
		page,
		limit,
		sortBy,
	)

	if err != nil {
		if strings.Contains(err.Error(), "invalid") ||
			strings.Contains(err.Error(), "at least 2 characters") {
			ErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}

		ErrorJSON(w, http.StatusInternalServerError, "Product search failed")
		return
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	JSONResponse(w, http.StatusOK, map[string]any{
		"data": products,
		"pagination": map[string]any{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}
