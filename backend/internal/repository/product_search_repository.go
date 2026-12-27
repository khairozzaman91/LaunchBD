package repository

import (
	"context"

	"launchbd/internal/model"
)

func (r *ProductRepository) Search(
	ctx context.Context,
	searchTerm string,
	categoryID int64,
	page int,
	limit int,
	sortBy string,
) ([]model.Product, int64, error) {
	searchPattern := "%" + searchTerm + "%"

	var total int64

	err := r.DB.QueryRowContext(
		ctx,
		`
		SELECT COUNT(*)
		FROM products
		WHERE (
			name ILIKE $1
			OR tagline ILIKE $1
			OR description ILIKE $1
		)
		AND ($2 = 0 OR category_id = $2)
		`,
		searchPattern,
		categoryID,
	).Scan(&total)

	if err != nil {
		return nil, 0, err
	}

	orderBy := "vote_count DESC, created_at ASC"

	if sortBy == "latest" {
		orderBy = "created_at DESC"
	}

	offset := (page - 1) * limit

	query := `
		SELECT
			id, name, slug, website_url, tagline,
			description, logo_url, category_id,
			COALESCE(creator_name, ''),
			COALESCE(social_link, ''),
			vote_count, created_at, updated_at
		FROM products
		WHERE (
			name ILIKE $1
			OR tagline ILIKE $1
			OR description ILIKE $1
		)
		AND ($2 = 0 OR category_id = $2)
		ORDER BY ` + orderBy + `
		LIMIT $3 OFFSET $4
	`

	rows, err := r.DB.QueryContext(
		ctx,
		query,
		searchPattern,
		categoryID,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products := make([]model.Product, 0)

	for rows.Next() {
		var product model.Product

		err := rows.Scan(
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
			return nil, 0, err
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
