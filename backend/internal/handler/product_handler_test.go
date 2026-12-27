package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"launchbd/internal/model"
	"launchbd/internal/service"
)

type productHandlerMockRepository struct {
	product  *model.Product
	products []model.Product
	total    int64

	createErr error
	getErr    error
	listErr   error
	searchErr error

	createdProduct *model.Product
	getSlug        string
	listLimit      int
	listOffset     int
	listCategoryID int64
	listSort       string

	searchTerm     string
	searchCategory int64
	searchPage     int
	searchLimit    int
	searchSort     string
}

func (m *productHandlerMockRepository) Create(
	ctx context.Context,
	product *model.Product,
) error {
	m.createdProduct = product

	if m.createErr != nil {
		return m.createErr
	}

	product.ID = 1
	product.VoteCount = 0
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	return nil
}

func (m *productHandlerMockRepository) GetBySlug(
	ctx context.Context,
	slug string,
) (*model.Product, error) {
	m.getSlug = slug

	if m.getErr != nil {
		return nil, m.getErr
	}

	return m.product, nil
}

func (m *productHandlerMockRepository) List(
	ctx context.Context,
	limit int,
	offset int,
	categoryID int64,
	sortBy string,
) ([]model.Product, int64, error) {
	m.listLimit = limit
	m.listOffset = offset
	m.listCategoryID = categoryID
	m.listSort = sortBy

	if m.listErr != nil {
		return nil, 0, m.listErr
	}

	return m.products, m.total, nil
}

func (m *productHandlerMockRepository) Search(
	ctx context.Context,
	searchTerm string,
	categoryID int64,
	page int,
	limit int,
	sortBy string,
) ([]model.Product, int64, error) {
	m.searchTerm = searchTerm
	m.searchCategory = categoryID
	m.searchPage = page
	m.searchLimit = limit
	m.searchSort = sortBy

	if m.searchErr != nil {
		return nil, 0, m.searchErr
	}

	return m.products, m.total, nil
}

func setupProductHandlerTest(
	t *testing.T,
) (*ProductHandler, *productHandlerMockRepository) {
	t.Helper()

	repo := &productHandlerMockRepository{}
	productService := service.NewProductService(repo)
	handler := NewProductHandler(productService)

	return handler, repo
}

func sampleProduct() *model.Product {
	now := time.Now()

	return &model.Product{
		ID:          1,
		Name:        "TaskFlow",
		Slug:        "taskflow",
		WebsiteURL:  "https://example.com",
		Tagline:     "A simple task management tool",
		Description: "A tool to manage daily tasks.",
		LogoURL:     "https://example.com/logo.png",
		CategoryID:  2,
		CreatorName: "Test Creator",
		SocialLink:  "https://linkedin.com",
		VoteCount:   5,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func validCreateProductJSON() string {
	return `{
		"name": "TaskFlow",
		"website_url": "https://example.com",
		"tagline": "A simple task management tool",
		"description": "A tool to manage daily tasks.",
		"logo_url": "https://example.com/logo.png",
		"category_id": 2,
		"creator_name": "Test Creator",
		"social_link": "https://linkedin.com"
	}`
}

// CREATE TESTS

func TestProductHandler_Create_Success(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products",
		strings.NewReader(validCreateProductJSON()),
	)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s",
			http.StatusCreated, rec.Code, rec.Body.String())
	}

	var response struct {
		Message string        `json:"message"`
		Data    model.Product `json:"data"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Message != "Product submitted successfully" {
		t.Errorf("unexpected message: %s", response.Message)
	}

	if response.Data.Slug != "taskflow" {
		t.Errorf("expected slug taskflow, got %s", response.Data.Slug)
	}

	if repo.createdProduct == nil {
		t.Fatal("expected repository Create to be called")
	}

	if repo.createdProduct.CategoryID != 2 {
		t.Errorf("expected category ID 2, got %d",
			repo.createdProduct.CategoryID)
	}
}

func TestProductHandler_Create_InvalidJSON(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products",
		strings.NewReader(`{"name":`),
	)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Create_UnknownField(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	body := `{
		"name": "TaskFlow",
		"unknown_field": "value"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Create_MultipleJSONValues(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	body := validCreateProductJSON() + ` {"another":"object"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	var response ErrorResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error != "Request must contain only one JSON object" {
		t.Errorf("unexpected error: %s", response.Error)
	}
}

func TestProductHandler_Create_ValidationError(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	body := `{
		"name": "",
		"website_url": "https://example.com",
		"tagline": "Test",
		"description": "Test description",
		"logo_url": "https://example.com/logo.png",
		"category_id": 2
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Create_RepositoryError(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.createErr = errors.New("duplicate key")

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products",
		strings.NewReader(validCreateProductJSON()),
	)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", rec.Code)
	}

	var response ErrorResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error != "Product could not be created. Check duplicate slug and category." {
		t.Errorf("unexpected error message: %s", response.Error)
	}
}

func TestProductHandler_Create_DeadlineExceeded(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.createErr = context.DeadlineExceeded

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products",
		strings.NewReader(validCreateProductJSON()),
	)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected status 504, got %d", rec.Code)
	}
}

// GET BY SLUG TESTS

func TestProductHandler_GetBySlug_Success(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.product = sampleProduct()

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/taskflow",
		nil,
	)
	req.SetPathValue("slug", "taskflow")

	rec := httptest.NewRecorder()

	handler.GetBySlug(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var response struct {
		Data model.Product `json:"data"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Data.Slug != "taskflow" {
		t.Errorf("expected slug taskflow, got %s", response.Data.Slug)
	}

	if repo.getSlug != "taskflow" {
		t.Errorf("expected slug taskflow passed to service, got %s",
			repo.getSlug)
	}
}

func TestProductHandler_GetBySlug_MissingSlug(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.GetBySlug(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_GetBySlug_NotFound(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.getErr = errors.New("product not found")

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/unknown",
		nil,
	)
	req.SetPathValue("slug", "unknown")

	rec := httptest.NewRecorder()

	handler.GetBySlug(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestProductHandler_GetBySlug_DeadlineExceeded(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.getErr = context.DeadlineExceeded

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/taskflow",
		nil,
	)
	req.SetPathValue("slug", "taskflow")

	rec := httptest.NewRecorder()

	handler.GetBySlug(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected status 504, got %d", rec.Code)
	}
}

// LIST TESTS

func TestProductHandler_List_Success(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)

	repo.products = []model.Product{*sampleProduct()}
	repo.total = 25

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products?page=2&limit=10&category_id=2&sort=latest",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var response struct {
		Data       []model.Product `json:"data"`
		Pagination struct {
			Page       int   `json:"page"`
			Limit      int   `json:"limit"`
			Total      int64 `json:"total"`
			TotalPages int64 `json:"total_pages"`
		} `json:"pagination"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Data) != 1 {
		t.Errorf("expected 1 product, got %d", len(response.Data))
	}

	if response.Pagination.Page != 2 ||
		response.Pagination.Limit != 10 ||
		response.Pagination.Total != 25 ||
		response.Pagination.TotalPages != 3 {
		t.Errorf("unexpected pagination: %+v", response.Pagination)
	}

	if repo.listOffset != 10 {
		t.Errorf("expected offset 10, got %d", repo.listOffset)
	}

	if repo.listSort != "latest" {
		t.Errorf("expected latest sort, got %s", repo.listSort)
	}

	if repo.listCategoryID != 2 {
		t.Errorf("expected category ID 2, got %d", repo.listCategoryID)
	}
}

func TestProductHandler_List_DefaultPagination(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if repo.listLimit != 10 {
		t.Errorf("expected default limit 10, got %d", repo.listLimit)
	}

	if repo.listOffset != 0 {
		t.Errorf("expected default offset 0, got %d", repo.listOffset)
	}

	if repo.listSort != "popular" {
		t.Errorf("expected default sort popular, got %s", repo.listSort)
	}
}

func TestProductHandler_List_InvalidPage(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products?page=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_List_InvalidLimit(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products?limit=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_List_InvalidCategoryID(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products?category_id=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_List_ServiceError(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.listErr = errors.New("database error")

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
}

// LEADERBOARD TESTS

func TestProductHandler_Leaderboard_Success(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)

	repo.products = []model.Product{*sampleProduct()}
	repo.total = 15

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/leaderboard?page=2&limit=5",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Leaderboard(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var response struct {
		Data       []model.Product `json:"data"`
		Pagination struct {
			Page       int   `json:"page"`
			Limit      int   `json:"limit"`
			Total      int64 `json:"total"`
			TotalPages int64 `json:"total_pages"`
		} `json:"pagination"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Pagination.Page != 2 ||
		response.Pagination.Limit != 5 ||
		response.Pagination.TotalPages != 3 {
		t.Errorf("unexpected pagination: %+v", response.Pagination)
	}

	if repo.listCategoryID != 0 {
		t.Errorf("expected category ID 0, got %d", repo.listCategoryID)
	}

	if repo.listSort != "popular" {
		t.Errorf("expected popular sort, got %s", repo.listSort)
	}

	if repo.listOffset != 5 {
		t.Errorf("expected offset 5, got %d", repo.listOffset)
	}
}

func TestProductHandler_Leaderboard_DefaultPagination(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/leaderboard",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Leaderboard(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if repo.listLimit != 10 {
		t.Errorf("expected default limit 10, got %d", repo.listLimit)
	}

	if repo.listOffset != 0 {
		t.Errorf("expected offset 0, got %d", repo.listOffset)
	}
}

func TestProductHandler_Leaderboard_InvalidPage(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/leaderboard?page=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Leaderboard(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Leaderboard_InvalidLimit(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/leaderboard?limit=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Leaderboard(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Leaderboard_ServiceError(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.listErr = errors.New("database error")

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/leaderboard",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Leaderboard(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
}

// SEARCH TESTS

func TestProductHandler_Search_Success(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)

	repo.products = []model.Product{*sampleProduct()}
	repo.total = 12

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/search?q=task&page=2&limit=5&category_id=2&sort=latest",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s",
			http.StatusOK, rec.Body.String())
	}

	var response struct {
		Data       []model.Product `json:"data"`
		Pagination struct {
			Page       int   `json:"page"`
			Limit      int   `json:"limit"`
			Total      int64 `json:"total"`
			TotalPages int64 `json:"total_pages"`
		} `json:"pagination"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Data) != 1 {
		t.Errorf("expected 1 product, got %d", len(response.Data))
	}

	if response.Pagination.Total != 12 ||
		response.Pagination.TotalPages != 3 {
		t.Errorf("unexpected pagination: %+v", response.Pagination)
	}

	if repo.searchTerm != "task" {
		t.Errorf("expected search term task, got %s", repo.searchTerm)
	}

	if repo.searchCategory != 2 {
		t.Errorf("expected category ID 2, got %d", repo.searchCategory)
	}

	if repo.searchPage != 2 || repo.searchLimit != 5 {
		t.Errorf("unexpected search pagination: page=%d limit=%d",
			repo.searchPage, repo.searchLimit)
	}

	if repo.searchSort != "latest" {
		t.Errorf("expected latest sort, got %s", repo.searchSort)
	}
}

func TestProductHandler_Search_DefaultPagination(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/search?q=go",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if repo.searchPage != 1 {
		t.Errorf("expected default page 1, got %d", repo.searchPage)
	}

	if repo.searchLimit != 10 {
		t.Errorf("expected default limit 10, got %d", repo.searchLimit)
	}

	if repo.searchSort != "popular" {
		t.Errorf("expected popular sort, got %s", repo.searchSort)
	}
}

func TestProductHandler_Search_InvalidSearchTerm(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/search?q=a",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	var response ErrorResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error != "search term must contain at least 2 characters" {
		t.Errorf("unexpected error: %s", response.Error)
	}
}

func TestProductHandler_Search_InvalidCategoryID(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/search?q=go&category_id=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Search_InvalidPage(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/search?q=go&page=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Search_InvalidLimit(t *testing.T) {
	handler, _ := setupProductHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/search?q=go&limit=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestProductHandler_Search_ServiceError(t *testing.T) {
	handler, repo := setupProductHandlerTest(t)
	repo.searchErr = errors.New("database error")

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/products/search?q=go",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
}
