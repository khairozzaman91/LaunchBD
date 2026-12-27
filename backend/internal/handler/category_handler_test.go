package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"launchbd/internal/repository"
	"launchbd/internal/service"

	"github.com/DATA-DOG/go-sqlmock"
)

func setupCategoryHandlerTest(t *testing.T) (*CategoryHandler, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	repo := repository.NewCategoryRepository(db)
	categoryService := service.NewCategoryService(repo)
	handler := NewCategoryHandler(categoryService)

	cleanup := func() {
		db.Close()
	}

	return handler, mock, cleanup
}

func TestCategoryHandler_GetAll_Success(t *testing.T) {
	handler, mock, cleanup := setupCategoryHandlerTest(t)
	defer cleanup()

	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id",
		"name",
		"slug",
		"created_at",
	}).
		AddRow(1, "Development", "development", now).
		AddRow(2, "Design", "design", now)

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	rec := httptest.NewRecorder()

	handler.GetAll(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected application/json content type")
	}

	var response struct {
		Data []struct {
			ID        int64     `json:"id"`
			Name      string    `json:"name"`
			Slug      string    `json:"slug"`
			CreatedAt time.Time `json:"created_at"`
		} `json:"data"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Data) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(response.Data))
	}

	if response.Data[0].Name != "Development" {
		t.Errorf("expected Development, got %s", response.Data[0].Name)
	}

	if response.Data[1].Name != "Design" {
		t.Errorf("expected Design, got %s", response.Data[1].Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryHandler_GetAll_EmptyResult(t *testing.T) {
	handler, mock, cleanup := setupCategoryHandlerTest(t)
	defer cleanup()

	rows := sqlmock.NewRows([]string{
		"id",
		"name",
		"slug",
		"created_at",
	})

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	rec := httptest.NewRecorder()

	handler.GetAll(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response struct {
		Data []any `json:"data"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Data) != 0 {
		t.Errorf("expected empty category list, got %d items", len(response.Data))
	}

	if response.Data == nil {
		t.Error("expected empty array, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryHandler_GetAll_ServiceError(t *testing.T) {
	handler, mock, cleanup := setupCategoryHandlerTest(t)
	defer cleanup()

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnError(errors.New("database error"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	rec := httptest.NewRecorder()

	handler.GetAll(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}

	var response ErrorResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Error != "Failed to retrieve categories" {
		t.Errorf("unexpected error message: %s", response.Error)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %v", err)
	}
}
