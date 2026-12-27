package model

import "time"

type Vote struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	VoterID   string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
