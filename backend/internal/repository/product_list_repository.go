package repository

import (
	"context"

	"launchbd/internal/model"
)

func (r *ProductRepository) List(
	ctx context.Context,
	limit int,
	offset int,
	categoryID int64,
	sortBy string,
) ([]model.Product, int64, error) {
	var total int64

	countQuery := `
		SELECT COUNT(*)
		FROM products
		WHERE ($1 = 0 OR category_id = $1)
	`

	err := r.DB.QueryRowContext(ctx, countQuery, categoryID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	orderBy := "vote_count DESC, created_at ASC"

	if sortBy == "latest" {
		orderBy = "created_at DESC"
	}

	query := `
		SELECT
			id, name, slug, website_url, tagline,
			description, logo_url, category_id,
			COALESCE(creator_name, ''),
			COALESCE(social_link, ''),
			vote_count, created_at, updated_at
		FROM products
		WHERE ($1 = 0 OR category_id = $1)
		ORDER BY ` + orderBy + `
		LIMIT $2 OFFSET $3
	`

	rows, err := r.DB.QueryContext(
		ctx,
		query,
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
