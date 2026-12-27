package model

import "time"

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	WebsiteURL  string    `json:"website_url"`
	Tagline     string    `json:"tagline"`
	Description string    `json:"description"`
	LogoURL     string    `json:"logo_url"`
	CategoryID  int64     `json:"category_id"`
	CreatorName string    `json:"creator_name,omitempty"`
	SocialLink  string    `json:"social_link,omitempty"`
	VoteCount   int64     `json:"vote_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateProductRequest struct {
	Name        string `json:"name"`
	WebsiteURL  string `json:"website_url"`
	Tagline     string `json:"tagline"`
	Description string `json:"description"`
	LogoURL     string `json:"logo_url"`
	CategoryID  int64  `json:"category_id"`
	CreatorName string `json:"creator_name"`
	SocialLink  string `json:"social_link"`
}
