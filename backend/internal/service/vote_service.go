
package service

import (
	"context"
	"errors"
	"strings"

	"launchbd/internal/model"
)

type VoteRepository interface {
	Create(
		ctx context.Context,
		productID int64,
		voterID string,
	) (*model.Vote, error)
}

type VoteService struct {
	Repository VoteRepository
}

func NewVoteService(repo VoteRepository) *VoteService {
	return &VoteService{Repository: repo}
}

func (s *VoteService) Create(
	ctx context.Context,
	productID int64,
	voterID string,
) (*model.Vote, error) {
	if productID <= 0 {
		return nil, errors.New("invalid product ID")
	}

	voterID = strings.TrimSpace(voterID)

	if voterID == "" || len(voterID) > 128 {
		return nil, errors.New("invalid voter ID")
	}

	return s.Repository.Create(ctx, productID, voterID)
}
