
package service

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"launchbd/internal/model"
)

// ProductRepository defines the methods required by ProductService.
type ProductRepository interface {
	Create(ctx context.Context, product *model.Product) error

	GetBySlug(ctx context.Context, slug string) (*model.Product, error)

	List(
		ctx context.Context,
		limit int,
		offset int,
		categoryID int64,
		sortBy string,
	) ([]model.Product, int64, error)

	Search(
		ctx context.Context,
		searchTerm string,
		categoryID int64,
		page int,
		limit int,
		sortBy string,
	) ([]model.Product, int64, error)
}

type ProductService struct {
	Repository ProductRepository
}

func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{Repository: repo}
}

func (s *ProductService) Create(
	ctx context.Context,
	req model.CreateProductRequest,
) (*model.Product, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.WebsiteURL = strings.TrimSpace(req.WebsiteURL)
	req.Tagline = strings.TrimSpace(req.Tagline)
	req.Description = strings.TrimSpace(req.Description)
	req.LogoURL = strings.TrimSpace(req.LogoURL)
	req.CreatorName = strings.TrimSpace(req.CreatorName)
	req.SocialLink = strings.TrimSpace(req.SocialLink)

	if req.Name == "" ||
		req.WebsiteURL == "" ||
		req.Tagline == "" ||
		req.Description == "" ||
		req.LogoURL == "" ||
		req.CategoryID <= 0 {
		return nil, errors.New("all required fields must be provided")
	}

	if len([]rune(req.Name)) > 150 {
		return nil, errors.New("product name must not exceed 150 characters")
	}

	if len([]rune(req.Tagline)) > 200 {
		return nil, errors.New("tagline must not exceed 200 characters")
	}

	if len([]rune(req.Description)) > 5000 {
		return nil, errors.New("description must not exceed 5000 characters")
	}

	if len([]rune(req.CreatorName)) > 100 {
		return nil, errors.New("creator name must not exceed 100 characters")
	}

	if len(req.WebsiteURL) > 2048 || len(req.LogoURL) > 2048 {
		return nil, errors.New("URL must not exceed 2048 characters")
	}

	if len(req.SocialLink) > 2048 {
		return nil, errors.New("social link must not exceed 2048 characters")
	}

	if !isValidHTTPURL(req.WebsiteURL) {
		return nil, errors.New("invalid website URL")
	}

	if !isValidHTTPURL(req.LogoURL) {
		return nil, errors.New("invalid logo URL")
	}

	if req.SocialLink != "" && !isValidHTTPURL(req.SocialLink) {
		return nil, errors.New("invalid social link URL")
	}

	slug := slugify(req.Name)
	if slug == "" {
		return nil, errors.New("product name cannot generate a valid slug")
	}

	product := &model.Product{
		Name:        req.Name,
		Slug:        slug,
		WebsiteURL:  req.WebsiteURL,
		Tagline:     req.Tagline,
		Description: req.Description,
		LogoURL:     req.LogoURL,
		CategoryID:  req.CategoryID,
		CreatorName: req.CreatorName,
		SocialLink:  req.SocialLink,
	}

	if err := s.Repository.Create(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

func isValidHTTPURL(value string) bool {
	u, err := url.ParseRequestURI(value)
	if err != nil {
		return false
	}

	return u.Hostname() != "" &&
		(strings.EqualFold(u.Scheme, "http") ||
			strings.EqualFold(u.Scheme, "https"))
}

func (s *ProductService) GetBySlug(
	ctx context.Context,
	slug string,
) (*model.Product, error) {
	return s.Repository.GetBySlug(ctx, slug)
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	var result strings.Builder
	lastHyphen := false

	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z',
			char >= '0' && char <= '9':
			result.WriteRune(char)
			lastHyphen = false

		default:
			if result.Len() > 0 && !lastHyphen {
				result.WriteByte('-')
				lastHyphen = true
			}
		}
	}

	return strings.Trim(result.String(), "-")
}

func (s *ProductService) List(
	ctx context.Context,
	page int,
	limit int,
	categoryID int64,
	sortBy string,
) ([]model.Product, int64, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 10
	}

	if sortBy != "latest" {
		sortBy = "popular"
	}

	offset := (page - 1) * limit

	return s.Repository.List(
		ctx,
		limit,
		offset,
		categoryID,
		sortBy,
	)
}

func (s *ProductService) Search(
	ctx context.Context,
	searchTerm string,
	categoryID int64,
	page int,
	limit int,
	sortBy string,
) ([]model.Product, int64, error) {
	searchTerm = strings.TrimSpace(searchTerm)

	if len(searchTerm) < 2 {
		return nil, 0, errors.New("search term must contain at least 2 characters")
	}

	if categoryID < 0 {
		return nil, 0, errors.New("invalid category ID")
	}

	if len(searchTerm) > 100 {
		return nil, 0, errors.New("search term must not exceed 100 characters")
	}

	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 10
	}

	if sortBy != "latest" {
		sortBy = "popular"
	}

	return s.Repository.Search(
		ctx,
		searchTerm,
		categoryID,
		page,
		limit,
		sortBy,
	)
}
