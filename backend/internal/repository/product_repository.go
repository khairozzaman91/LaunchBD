package repository

import (
	"context"
	"database/sql"

	"launchbd/internal/model"
)

type ProductRepository struct {
	DB *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

func (r *ProductRepository) Create(
	ctx context.Context,
	product *model.Product,
) error {
	query := `
		INSERT INTO products (
			name, slug, website_url, tagline,
			description, logo_url, category_id,
			creator_name, social_link
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), NULLIF($9, ''))
		RETURNING id, vote_count, created_at, updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		product.Name,
		product.Slug,
		product.WebsiteURL,
		product.Tagline,
		product.Description,
		product.LogoURL,
		product.CategoryID,
		product.CreatorName,
		product.SocialLink,
	).Scan(
		&product.ID,
		&product.VoteCount,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
}

func (r *ProductRepository) GetBySlug(
	ctx context.Context,
	slug string,
) (*model.Product, error) {
	query := `
		SELECT
			id, name, slug, website_url, tagline,
			description, logo_url, category_id,
			COALESCE(creator_name, ''),
			COALESCE(social_link, ''),
			vote_count, created_at, updated_at
		FROM products
		WHERE slug = $1
	`

	var product model.Product

	err := r.DB.QueryRowContext(ctx, query, slug).Scan(
		&product.ID,
		&product.Name,
		&product.Slug,
		&product.WebsiteURL,
		&product.Tagline,
		&product.Description,
		&product.LogoURL,
		&product.CategoryID,
		&product.CreatorName,
		&product.SocialLink,
		&product.VoteCount,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &product, nil
}
