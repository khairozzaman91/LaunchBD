package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCategoryRepository_GetAll_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()

	rows := sqlmock.NewRows(
		[]string{"id", "name", "slug", "created_at"},
	).
		AddRow(1, "Development", "development", now).
		AddRow(2, "Design", "design", now)

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnRows(rows)

	repo := NewCategoryRepository(db)

	result, err := repo.GetAll(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(result))
	}

	if result[0].ID != 1 {
		t.Errorf("expected first category ID 1, got %d", result[0].ID)
	}

	if result[0].Name != "Development" {
		t.Errorf("expected Development, got %s", result[0].Name)
	}

	if result[0].Slug != "development" {
		t.Errorf("expected development, got %s", result[0].Slug)
	}

	if !result[0].CreatedAt.Equal(now) {
		t.Error("first category CreatedAt mismatch")
	}

	if result[1].Name != "Design" {
		t.Errorf("expected Design, got %s", result[1].Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryRepository_GetAll_EmptyResult(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnRows(
			sqlmock.NewRows(
				[]string{"id", "name", "slug", "created_at"},
			),
		)

	repo := NewCategoryRepository(db)

	result, err := repo.GetAll(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected empty slice, got nil")
	}

	if len(result) != 0 {
		t.Errorf("expected 0 categories, got %d", len(result))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryRepository_GetAll_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("database query failed")

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnError(expectedErr)

	repo := NewCategoryRepository(db)

	result, err := repo.GetAll(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected query error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryRepository_GetAll_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows(
		[]string{"id", "name", "slug", "created_at"},
	).AddRow(
		"invalid-id",
		"Development",
		"development",
		time.Now(),
	)

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnRows(rows)

	repo := NewCategoryRepository(db)

	result, err := repo.GetAll(context.Background())

	if err == nil {
		t.Fatal("expected scan error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryRepository_GetAll_RowsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("rows iteration failed")

	rows := sqlmock.NewRows(
		[]string{"id", "name", "slug", "created_at"},
	).
		AddRow(1, "Development", "development", time.Now()).
		RowError(0, expectedErr)

	mock.ExpectQuery("SELECT id, name, slug, created_at").
		WillReturnRows(rows)

	repo := NewCategoryRepository(db)

	result, err := repo.GetAll(context.Background())

	if err == nil {
		t.Fatal("expected rows error, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected rows error %v, got %v", expectedErr, err)
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
