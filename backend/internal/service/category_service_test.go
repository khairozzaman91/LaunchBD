
package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"launchbd/internal/model"
)

var errCategoryRepository = errors.New("category repository error")

type mockCategoryRepository struct {
	categories []model.Category
	err        error
	called     bool
}

func (m *mockCategoryRepository) GetAll(
	ctx context.Context,
) ([]model.Category, error) {
	m.called = true

	if m.err != nil {
		return nil, m.err
	}

	return m.categories, nil
}

func TestCategoryService_GetAll_Success(t *testing.T) {
	now := time.Now()

	expected := []model.Category{
		{
			ID:        1,
			Name:      "Development",
			Slug:      "development",
			CreatedAt: now,
		},
		{
			ID:        2,
			Name:      "Design",
			Slug:      "design",
			CreatedAt: now,
		},
	}

	repo := &mockCategoryRepository{
		categories: expected,
	}

	service := NewCategoryService(repo)

	result, err := service.GetAll(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected categories %v, got %v", expected, result)
	}

	if !repo.called {
		t.Error("expected repository GetAll to be called")
	}
}

func TestCategoryService_GetAll_EmptyResult(t *testing.T) {
	repo := &mockCategoryRepository{
		categories: []model.Category{},
	}

	service := NewCategoryService(repo)

	result, err := service.GetAll(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected empty categories, got %v", result)
	}

	if !repo.called {
		t.Error("expected repository GetAll to be called")
	}
}

func TestCategoryService_GetAll_RepositoryError(t *testing.T) {
	repo := &mockCategoryRepository{
		err: errCategoryRepository,
	}

	service := NewCategoryService(repo)

	result, err := service.GetAll(context.Background())

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, errCategoryRepository) {
		t.Errorf("expected repository error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if !repo.called {
		t.Error("expected repository GetAll to be called")
	}
}

func TestCategoryService_GetAll_ReturnedCategoriesVerification(t *testing.T) {
	now := time.Now()

	expected := []model.Category{
		{
			ID:        10,
			Name:      "Backend",
			Slug:      "backend",
			CreatedAt: now,
		},
		{
			ID:        20,
			Name:      "Frontend",
			Slug:      "frontend",
			CreatedAt: now,
		},
	}

	repo := &mockCategoryRepository{
		categories: expected,
	}

	service := NewCategoryService(repo)

	result, err := service.GetAll(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != len(expected) {
		t.Fatalf(
			"expected %d categories, got %d",
			len(expected),
			len(result),
		)
	}

	for i, category := range expected {
		if result[i].ID != category.ID {
			t.Errorf("category %d: expected ID %d, got %d",
				i, category.ID, result[i].ID)
		}

		if result[i].Name != category.Name {
			t.Errorf("category %d: expected Name %s, got %s",
				i, category.Name, result[i].Name)
		}

		if result[i].Slug != category.Slug {
			t.Errorf("category %d: expected Slug %s, got %s",
				i, category.Slug, result[i].Slug)
		}

		if !result[i].CreatedAt.Equal(category.CreatedAt) {
			t.Errorf("category %d: CreatedAt mismatch", i)
		}
	}
}
