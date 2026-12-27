
package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"launchbd/internal/model"
)

var (
	errVoteRepository = errors.New("vote repository error")
	errTestAlreadyVoted = errors.New("already voted")
	errTestProductNotFound = errors.New("product not found")
)

type mockVoteRepository struct {
	vote      *model.Vote
	err       error
	called    bool
	productID int64
	voterID   string
}

func (m *mockVoteRepository) Create(
	ctx context.Context,
	productID int64,
	voterID string,
) (*model.Vote, error) {
	m.called = true
	m.productID = productID
	m.voterID = voterID

	if m.err != nil {
		return nil, m.err
	}

	return m.vote, nil
}

func TestVoteService_Create_Success(t *testing.T) {
	now := time.Now()

	expected := &model.Vote{
		ID:        1,
		ProductID: 10,
		VoterID:   "voter-001",
		CreatedAt: now,
	}

	repo := &mockVoteRepository{
		vote: expected,
	}

	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected vote, got nil")
	}

	if result.ID != expected.ID {
		t.Errorf("expected ID %d, got %d", expected.ID, result.ID)
	}

	if result.ProductID != expected.ProductID {
		t.Errorf(
			"expected ProductID %d, got %d",
			expected.ProductID,
			result.ProductID,
		)
	}

	if result.VoterID != expected.VoterID {
		t.Errorf(
			"expected VoterID %s, got %s",
			expected.VoterID,
			result.VoterID,
		)
	}

	if !result.CreatedAt.Equal(expected.CreatedAt) {
		t.Error("expected CreatedAt to match")
	}

	if !repo.called {
		t.Error("expected repository Create to be called")
	}

	if repo.productID != 10 {
		t.Errorf("expected repository productID 10, got %d", repo.productID)
	}

	if repo.voterID != "voter-001" {
		t.Errorf("expected voterID voter-001, got %s", repo.voterID)
	}
}

func TestVoteService_Create_InvalidProductID(t *testing.T) {
	tests := []struct {
		name      string
		productID int64
	}{
		{
			name:      "zero product ID",
			productID: 0,
		},
		{
			name:      "negative product ID",
			productID: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockVoteRepository{}
			service := NewVoteService(repo)

			result, err := service.Create(
				context.Background(),
				tt.productID,
				"voter-001",
			)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if err.Error() != "invalid product ID" {
				t.Errorf("unexpected error: %v", err)
			}

			if result != nil {
				t.Errorf("expected nil vote, got %v", result)
			}

			if repo.called {
				t.Error("repository should not be called")
			}
		})
	}
}

func TestVoteService_Create_EmptyVoterID(t *testing.T) {
	repo := &mockVoteRepository{}
	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		10,
		"",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "invalid voter ID" {
		t.Errorf("unexpected error: %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if repo.called {
		t.Error("repository should not be called")
	}
}

func TestVoteService_Create_WhitespaceVoterID(t *testing.T) {
	repo := &mockVoteRepository{}
	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		10,
		"   \t\n  ",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "invalid voter ID" {
		t.Errorf("unexpected error: %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if repo.called {
		t.Error("repository should not be called")
	}
}

func TestVoteService_Create_VoterIDTooLong(t *testing.T) {
	voterID := strings.Repeat("a", 129)

	repo := &mockVoteRepository{}
	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		10,
		voterID,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "invalid voter ID" {
		t.Errorf("unexpected error: %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if repo.called {
		t.Error("repository should not be called")
	}
}

func TestVoteService_Create_VoterIDMaximumLength(t *testing.T) {
	voterID := strings.Repeat("a", 128)

	repo := &mockVoteRepository{
		vote: &model.Vote{
			ID:        1,
			ProductID: 10,
			VoterID:   voterID,
		},
	}

	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		10,
		voterID,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected vote, got nil")
	}

	if !repo.called {
		t.Error("expected repository to be called")
	}

	if repo.voterID != voterID {
		t.Error("repository received incorrect voter ID")
	}
}

func TestVoteService_Create_VoterIDTrimming(t *testing.T) {
	repo := &mockVoteRepository{
		vote: &model.Vote{
			ID:        1,
			ProductID: 10,
			VoterID:   "voter-001",
		},
	}

	service := NewVoteService(repo)

	_, err := service.Create(
		context.Background(),
		10,
		"  voter-001  ",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.voterID != "voter-001" {
		t.Errorf(
			"expected trimmed voter ID 'voter-001', got '%s'",
			repo.voterID,
		)
	}
}

func TestVoteService_Create_RepositoryError(t *testing.T) {
	repo := &mockVoteRepository{
		err: errVoteRepository,
	}

	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if err == nil {
		t.Fatal("expected repository error, got nil")
	}

	if !errors.Is(err, errVoteRepository) {
		t.Errorf("expected repository error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if !repo.called {
		t.Error("expected repository to be called")
	}
}

func TestVoteService_Create_AlreadyVoted(t *testing.T) {
	repo := &mockVoteRepository{
		err: errTestAlreadyVoted,
	}

	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if !errors.Is(err, errTestAlreadyVoted) {
		t.Errorf("expected already voted error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}
}

func TestVoteService_Create_ProductNotFound(t *testing.T) {
	repo := &mockVoteRepository{
		err: errTestProductNotFound,
	}

	service := NewVoteService(repo)

	result, err := service.Create(
		context.Background(),
		999,
		"voter-001",
	)

	if !errors.Is(err, errTestProductNotFound) {
		t.Errorf("expected product not found error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}
}
