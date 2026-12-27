
package service

import (
	"context"

	"launchbd/internal/model"
)

type CategoryRepository interface {
	GetAll(ctx context.Context) ([]model.Category, error)
}

type CategoryService struct {
	Repository CategoryRepository
}

func NewCategoryService(repo CategoryRepository) *CategoryService {
	return &CategoryService{
		Repository: repo,
	}
}

func (s *CategoryService) GetAll(ctx context.Context) ([]model.Category, error) {
	return s.Repository.GetAll(ctx)
}
