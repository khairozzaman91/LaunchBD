package repository

import (
	"context"
	"database/sql"
	"errors"

	"launchbd/internal/model"
)

var (
	ErrAlreadyVoted    = errors.New("already voted")
	ErrProductNotFound = errors.New("product not found")
)

type VoteRepository struct {
	DB *sql.DB
}

func NewVoteRepository(db *sql.DB) *VoteRepository {
	return &VoteRepository{DB: db}
}

func (r *VoteRepository) Create(
	ctx context.Context,
	productID int64,
	voterID string,
) (*model.Vote, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var id int64

	err = tx.QueryRowContext(
		ctx,
		`SELECT id FROM products WHERE id = $1 FOR UPDATE`,
		productID,
	).Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	vote := &model.Vote{
		ProductID: productID,
		VoterID:   voterID,
	}

	err = tx.QueryRowContext(
		ctx,
		`
		INSERT INTO votes (product_id, voter_id)
		VALUES ($1, $2)
		ON CONFLICT (product_id, voter_id) DO NOTHING
		RETURNING id, created_at
		`,
		productID,
		voterID,
	).Scan(&vote.ID, &vote.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAlreadyVoted
	}
	if err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(
		ctx,
		`
		UPDATE products
		SET vote_count = vote_count + 1,
		    updated_at = NOW()
		WHERE id = $1
		`,
		productID,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return vote, nil
}
