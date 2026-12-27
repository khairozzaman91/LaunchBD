package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"launchbd/internal/model"
)

type mockProductRepository struct {
	createErr error

	createdProduct *model.Product

	getProduct *model.Product
	getErr     error

	listProducts []model.Product
	listTotal    int64
	listErr      error

	searchProducts []model.Product
	searchTotal    int64
	searchErr      error

	listLimit      int
	listOffset     int
	listCategoryID int64
	listSortBy     string

	searchTerm     string
	searchCategory int64
	searchPage     int
	searchLimit    int
	searchSortBy   string
}

func (m *mockProductRepository) Create(
	ctx context.Context,
	product *model.Product,
) error {
	if m.createErr != nil {
		return m.createErr
	}

	m.createdProduct = product
	return nil
}

func (m *mockProductRepository) GetBySlug(
	ctx context.Context,
	slug string,
) (*model.Product, error) {
	return m.getProduct, m.getErr
}

func (m *mockProductRepository) List(
	ctx context.Context,
	limit int,
	offset int,
	categoryID int64,
	sortBy string,
) ([]model.Product, int64, error) {
	m.listLimit = limit
	m.listOffset = offset
	m.listCategoryID = categoryID
	m.listSortBy = sortBy

	return m.listProducts, m.listTotal, m.listErr
}

func (m *mockProductRepository) Search(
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
	m.searchSortBy = sortBy

	return m.searchProducts, m.searchTotal, m.searchErr
}

var errMockRepository = errors.New("mock repository error")

func TestProductService_Create_Success(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	req := model.CreateProductRequest{
		Name:        "  TaskFlow  ",
		WebsiteURL:  "https://example.com",
		Tagline:     "  Manage your tasks  ",
		Description: "A simple task management tool.",
		LogoURL:     "https://example.com/logo.png",
		CategoryID:  2,
		CreatorName: "  Test Creator  ",
		SocialLink:  "https://linkedin.com",
	}

	product, err := service.Create(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if product == nil {
		t.Fatal("expected product, got nil")
	}

	if product.Name != "TaskFlow" {
		t.Errorf("expected name TaskFlow, got %s", product.Name)
	}

	if product.Tagline != "Manage your tasks" {
		t.Errorf("unexpected tagline: %s", product.Tagline)
	}

	if product.CreatorName != "Test Creator" {
		t.Errorf("unexpected creator name: %s", product.CreatorName)
	}

	if product.Slug != "taskflow" {
		t.Errorf("expected slug taskflow, got %s", product.Slug)
	}

	if repo.createdProduct == nil {
		t.Fatal("expected repository Create to be called")
	}
}

func TestProductService_Create_RequiredFields(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	req := model.CreateProductRequest{
		Name: "TaskFlow",
	}

	product, err := service.Create(context.Background(), req)

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if product != nil {
		t.Fatal("expected nil product")
	}

	if err.Error() != "all required fields must be provided" {
		t.Errorf("unexpected error: %v", err)
	}

	if repo.createdProduct != nil {
		t.Error("repository should not be called")
	}
}

func TestProductService_Create_InvalidWebsiteURL(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	req := model.CreateProductRequest{
		Name:        "TaskFlow",
		WebsiteURL:  "ftp://example.com",
		Tagline:     "Manage your tasks",
		Description: "A simple task management tool.",
		LogoURL:     "https://example.com/logo.png",
		CategoryID:  2,
	}

	product, err := service.Create(context.Background(), req)

	if err == nil {
		t.Fatal("expected invalid website URL error")
	}

	if product != nil {
		t.Fatal("expected nil product")
	}

	if err.Error() != "invalid website URL" {
		t.Errorf("unexpected error: %v", err)
	}

	if repo.createdProduct != nil {
		t.Error("repository should not be called")
	}
}

func TestProductService_Create_RepositoryError(t *testing.T) {
	repo := &mockProductRepository{
		createErr: errMockRepository,
	}

	service := NewProductService(repo)

	req := model.CreateProductRequest{
		Name:        "TaskFlow",
		WebsiteURL:  "https://example.com",
		Tagline:     "Manage your tasks",
		Description: "A simple task management tool.",
		LogoURL:     "https://example.com/logo.png",
		CategoryID:  2,
	}

	product, err := service.Create(context.Background(), req)

	if err == nil {
		t.Fatal("expected repository error")
	}

	if !errors.Is(err, errMockRepository) {
		t.Errorf("expected repository error, got: %v", err)
	}

	if product != nil {
		t.Fatal("expected nil product")
	}
}

func TestProductService_List_Success(t *testing.T) {
	repo := &mockProductRepository{
		listProducts: []model.Product{
			{
				ID:   1,
				Name: "TaskFlow",
				Slug: "taskflow",
			},
		},
		listTotal: 1,
	}

	service := NewProductService(repo)

	products, total, err := service.List(
		context.Background(),
		2,
		10,
		2,
		"latest",
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}

	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}

	if repo.listLimit != 10 {
		t.Errorf("expected limit 10, got %d", repo.listLimit)
	}

	if repo.listOffset != 10 {
		t.Errorf("expected offset 10, got %d", repo.listOffset)
	}

	if repo.listCategoryID != 2 {
		t.Errorf("expected category ID 2, got %d", repo.listCategoryID)
	}

	if repo.listSortBy != "latest" {
		t.Errorf("expected latest sorting, got %s", repo.listSortBy)
	}
}

func TestProductService_List_DefaultValues(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	_, _, err := service.List(
		context.Background(),
		0,
		0,
		0,
		"invalid",
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if repo.listLimit != 10 {
		t.Errorf("expected default limit 10, got %d", repo.listLimit)
	}

	if repo.listOffset != 0 {
		t.Errorf("expected offset 0, got %d", repo.listOffset)
	}

	if repo.listSortBy != "popular" {
		t.Errorf("expected popular sorting, got %s", repo.listSortBy)
	}
}

// ==========================================
// CREATE TESTS
// ==========================================

func TestProductService_Create_InvalidLogoURL(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	req := model.CreateProductRequest{
		Name:        "TaskFlow",
		WebsiteURL:  "https://example.com",
		Tagline:     "Manage tasks",
		Description: "Task management tool",
		LogoURL:     "invalid-url",
		CategoryID:  2,
	}

	product, err := service.Create(context.Background(), req)

	if err == nil || err.Error() != "invalid logo URL" {
		t.Fatalf("expected invalid logo URL error, got: %v", err)
	}

	if product != nil {
		t.Error("expected nil product")
	}
}

func TestProductService_Create_InvalidSocialLink(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	req := model.CreateProductRequest{
		Name:        "TaskFlow",
		WebsiteURL:  "https://example.com",
		Tagline:     "Manage tasks",
		Description: "Task management tool",
		LogoURL:     "https://example.com/logo.png",
		CategoryID:  2,
		SocialLink:  "invalid-url",
	}

	product, err := service.Create(context.Background(), req)

	if err == nil || err.Error() != "invalid social link URL" {
		t.Fatalf("expected invalid social link error, got: %v", err)
	}

	if product != nil {
		t.Error("expected nil product")
	}
}

func TestProductService_Create_InvalidSlug(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	req := model.CreateProductRequest{
		Name:        "বাংলা",
		WebsiteURL:  "https://example.com",
		Tagline:     "Manage tasks",
		Description: "Task management tool",
		LogoURL:     "https://example.com/logo.png",
		CategoryID:  2,
	}

	product, err := service.Create(context.Background(), req)

	if err == nil || err.Error() != "product name cannot generate a valid slug" {
		t.Fatalf("expected invalid slug error, got: %v", err)
	}

	if product != nil {
		t.Error("expected nil product")
	}
}

func TestProductService_Create_MaximumFieldLengths(t *testing.T) {
	tests := []struct {
		name        string
		modify      func(*model.CreateProductRequest)
		expectedErr string
	}{
		{
			name: "Name",
			modify: func(req *model.CreateProductRequest) {
				req.Name = strings.Repeat("a", 151)
			},
			expectedErr: "product name must not exceed 150 characters",
		},
		{
			name: "Tagline",
			modify: func(req *model.CreateProductRequest) {
				req.Tagline = strings.Repeat("a", 201)
			},
			expectedErr: "tagline must not exceed 200 characters",
		},
		{
			name: "Description",
			modify: func(req *model.CreateProductRequest) {
				req.Description = strings.Repeat("a", 5001)
			},
			expectedErr: "description must not exceed 5000 characters",
		},
		{
			name: "CreatorName",
			modify: func(req *model.CreateProductRequest) {
				req.CreatorName = strings.Repeat("a", 101)
			},
			expectedErr: "creator name must not exceed 100 characters",
		},
		{
			name: "WebsiteURL",
			modify: func(req *model.CreateProductRequest) {
				req.WebsiteURL = "https://" + strings.Repeat("a", 2042)
			},
			expectedErr: "URL must not exceed 2048 characters",
		},
		{
			name: "LogoURL",
			modify: func(req *model.CreateProductRequest) {
				req.LogoURL = "https://" + strings.Repeat("a", 2042)
			},
			expectedErr: "URL must not exceed 2048 characters",
		},
		{
			name: "SocialLink",
			modify: func(req *model.CreateProductRequest) {
				req.SocialLink = "https://" + strings.Repeat("a", 2042)
			},
			expectedErr: "social link must not exceed 2048 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockProductRepository{}
			service := NewProductService(repo)

			req := model.CreateProductRequest{
				Name:        "TaskFlow",
				WebsiteURL:  "https://example.com",
				Tagline:     "Manage tasks",
				Description: "Task management tool",
				LogoURL:     "https://example.com/logo.png",
				CategoryID:  2,
			}

			tt.modify(&req)

			product, err := service.Create(context.Background(), req)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if err.Error() != tt.expectedErr {
				t.Errorf("expected %q, got %q", tt.expectedErr, err.Error())
			}

			if product != nil {
				t.Error("expected nil product")
			}

			if repo.createdProduct != nil {
				t.Error("repository should not be called")
			}
		})
	}
}

// ==========================================
// GET BY SLUG TESTS
// ==========================================

func TestProductService_GetBySlug_Success(t *testing.T) {
	expected := &model.Product{
		ID:   1,
		Name: "TaskFlow",
		Slug: "taskflow",
	}

	repo := &mockProductRepository{
		getProduct: expected,
	}

	service := NewProductService(repo)

	product, err := service.GetBySlug(
		context.Background(),
		"taskflow",
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if product == nil {
		t.Fatal("expected product, got nil")
	}

	if product.Slug != "taskflow" {
		t.Errorf("expected slug taskflow, got %s", product.Slug)
	}
}

func TestProductService_GetBySlug_RepositoryError(t *testing.T) {
	repo := &mockProductRepository{
		getErr: errMockRepository,
	}

	service := NewProductService(repo)

	product, err := service.GetBySlug(
		context.Background(),
		"taskflow",
	)

	if !errors.Is(err, errMockRepository) {
		t.Fatalf("expected repository error, got: %v", err)
	}

	if product != nil {
		t.Error("expected nil product")
	}
}

// ==========================================
// LIST TESTS
// ==========================================

func TestProductService_List_RepositoryError(t *testing.T) {
	repo := &mockProductRepository{
		listErr: errMockRepository,
	}

	service := NewProductService(repo)

	products, total, err := service.List(
		context.Background(),
		1,
		10,
		0,
		"popular",
	)

	if !errors.Is(err, errMockRepository) {
		t.Fatalf("expected repository error, got: %v", err)
	}

	if products != nil {
		t.Error("expected nil products")
	}

	if total != 0 {
		t.Errorf("expected total 0, got %d", total)
	}
}

// ==========================================
// SEARCH TESTS
// ==========================================

func TestProductService_Search_Success(t *testing.T) {
	repo := &mockProductRepository{
		searchProducts: []model.Product{
			{
				ID:   1,
				Name: "TaskFlow",
				Slug: "taskflow",
			},
		},
		searchTotal: 1,
	}

	service := NewProductService(repo)

	products, total, err := service.Search(
		context.Background(),
		" TaskFlow ",
		2,
		2,
		10,
		"latest",
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}

	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}

	if repo.searchTerm != "TaskFlow" {
		t.Errorf("expected trimmed search term, got %q", repo.searchTerm)
	}

	if repo.searchCategory != 2 {
		t.Errorf("expected category 2, got %d", repo.searchCategory)
	}

	if repo.searchPage != 2 {
		t.Errorf("expected page 2, got %d", repo.searchPage)
	}

	if repo.searchLimit != 10 {
		t.Errorf("expected limit 10, got %d", repo.searchLimit)
	}

	if repo.searchSortBy != "latest" {
		t.Errorf("expected latest sorting, got %s", repo.searchSortBy)
	}
}

func TestProductService_Search_InvalidInputs(t *testing.T) {
	tests := []struct {
		name        string
		searchTerm  string
		categoryID  int64
		expectedErr string
	}{
		{
			name:        "Empty search term",
			searchTerm:  "",
			categoryID:  0,
			expectedErr: "search term must contain at least 2 characters",
		},
		{
			name:        "Short search term",
			searchTerm:  "a",
			categoryID:  0,
			expectedErr: "search term must contain at least 2 characters",
		},
		{
			name:        "Invalid category",
			searchTerm:  "TaskFlow",
			categoryID:  -1,
			expectedErr: "invalid category ID",
		},
		{
			name:        "Long search term",
			searchTerm:  strings.Repeat("a", 101),
			categoryID:  0,
			expectedErr: "search term must not exceed 100 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockProductRepository{}
			service := NewProductService(repo)

			products, total, err := service.Search(
				context.Background(),
				tt.searchTerm,
				tt.categoryID,
				1,
				10,
				"popular",
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if err.Error() != tt.expectedErr {
				t.Errorf("expected %q, got %q", tt.expectedErr, err.Error())
			}

			if products != nil {
				t.Error("expected nil products")
			}

			if total != 0 {
				t.Errorf("expected total 0, got %d", total)
			}
		})
	}
}

func TestProductService_Search_DefaultValues(t *testing.T) {
	repo := &mockProductRepository{}
	service := NewProductService(repo)

	_, _, err := service.Search(
		context.Background(),
		"TaskFlow",
		0,
		0,
		0,
		"invalid",
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if repo.searchPage != 1 {
		t.Errorf("expected page 1, got %d", repo.searchPage)
	}

	if repo.searchLimit != 10 {
		t.Errorf("expected limit 10, got %d", repo.searchLimit)
	}

	if repo.searchSortBy != "popular" {
		t.Errorf("expected popular sorting, got %s", repo.searchSortBy)
	}
}

func TestProductService_Search_RepositoryError(t *testing.T) {
	repo := &mockProductRepository{
		searchErr: errMockRepository,
	}

	service := NewProductService(repo)

	products, total, err := service.Search(
		context.Background(),
		"TaskFlow",
		0,
		1,
		10,
		"popular",
	)

	if !errors.Is(err, errMockRepository) {
		t.Fatalf("expected repository error, got: %v", err)
	}

	if products != nil {
		t.Error("expected nil products")
	}

	if total != 0 {
		t.Errorf("expected total 0, got %d", total)
	}
}
