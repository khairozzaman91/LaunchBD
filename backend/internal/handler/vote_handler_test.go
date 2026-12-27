package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"launchbd/internal/model"
	"launchbd/internal/repository"
	"launchbd/internal/service"
)

type voteHandlerMockRepository struct {
	vote      *model.Vote
	createErr error
	productID int64
	voterID   string
}

func (m *voteHandlerMockRepository) Create(
	ctx context.Context,
	productID int64,
	voterID string,
) (*model.Vote, error) {
	m.productID = productID
	m.voterID = voterID

	if m.createErr != nil {
		return nil, m.createErr
	}

	return m.vote, nil
}

func setupVoteHandlerTest(
	t *testing.T,
) (*VoteHandler, *voteHandlerMockRepository) {
	t.Helper()

	repo := &voteHandlerMockRepository{}
	voteService := service.NewVoteService(repo)
	handler := NewVoteHandler(voteService)

	return handler, repo
}

func validVoteJSON() string {
	return `{"voter_id":"anonymous-user-123"}`
}

func TestVoteHandler_Create_Success(t *testing.T) {
	handler, repo := setupVoteHandlerTest(t)

	now := time.Now()

	repo.vote = &model.Vote{
		ID:        1,
		ProductID: 10,
		VoterID:   "anonymous-user-123",
		CreatedAt: now,
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/10/votes",
		strings.NewReader(validVoteJSON()),
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s",
			rec.Code, rec.Body.String())
	}

	var response struct {
		Message string     `json:"message"`
		Data    model.Vote `json:"data"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Message != "Vote submitted successfully" {
		t.Errorf("unexpected message: %s", response.Message)
	}

	if response.Data.ID != 1 {
		t.Errorf("expected vote ID 1, got %d", response.Data.ID)
	}

	if response.Data.ProductID != 10 {
		t.Errorf("expected product ID 10, got %d",
			response.Data.ProductID)
	}

	if repo.productID != 10 {
		t.Errorf("expected repository product ID 10, got %d",
			repo.productID)
	}

	if repo.voterID != "anonymous-user-123" {
		t.Errorf("unexpected voter ID: %s", repo.voterID)
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Error("expected application/json content type")
	}
}

func TestVoteHandler_Create_InvalidProductID(t *testing.T) {
	testCases := []struct {
		name string
		id   string
	}{
		{name: "Invalid ID", id: "abc"},
		{name: "Zero ID", id: "0"},
		{name: "Negative ID", id: "-1"},
		{name: "Empty ID", id: ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			handler, _ := setupVoteHandlerTest(t)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/products/"+tc.id+"/votes",
				strings.NewReader(validVoteJSON()),
			)

			req.SetPathValue("id", tc.id)

			rec := httptest.NewRecorder()

			handler.Create(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rec.Code)
			}
		})
	}
}

func TestVoteHandler_Create_InvalidJSON(t *testing.T) {
	handler, _ := setupVoteHandlerTest(t)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/10/votes",
		strings.NewReader(`{"voter_id":`),
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestVoteHandler_Create_UnknownJSONField(t *testing.T) {
	handler, _ := setupVoteHandlerTest(t)

	body := `{
		"voter_id": "anonymous-user-123",
		"unknown": "value"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/10/votes",
		strings.NewReader(body),
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestVoteHandler_Create_MissingVoterID(t *testing.T) {
	testCases := []struct {
		name string
		body string
	}{
		{
			name: "Empty voter ID",
			body: `{"voter_id":""}`,
		},
		{
			name: "Missing voter ID",
			body: `{}`,
		},
		{
			name: "Whitespace voter ID",
			body: `{"voter_id":"   "}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			handler, _ := setupVoteHandlerTest(t)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/products/10/votes",
				strings.NewReader(tc.body),
			)
			req.SetPathValue("id", "10")

			rec := httptest.NewRecorder()

			handler.Create(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rec.Code)
			}

			var response ErrorResponse

			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response.Error != "voter_id is required" {
				t.Errorf("unexpected error: %s", response.Error)
			}
		})
	}
}

func TestVoteHandler_Create_AlreadyVoted(t *testing.T) {
	handler, repo := setupVoteHandlerTest(t)

	repo.createErr = repository.ErrAlreadyVoted

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/10/votes",
		strings.NewReader(validVoteJSON()),
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", rec.Code)
	}

	var response ErrorResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error != "You have already voted for this product" {
		t.Errorf("unexpected error: %s", response.Error)
	}
}

func TestVoteHandler_Create_ProductNotFound(t *testing.T) {
	handler, repo := setupVoteHandlerTest(t)

	repo.createErr = repository.ErrProductNotFound

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/999/votes",
		strings.NewReader(validVoteJSON()),
	)
	req.SetPathValue("id", "999")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestVoteHandler_Create_InvalidVoterID(t *testing.T) {
	handler, repo := setupVoteHandlerTest(t)

	repo.createErr = errors.New("invalid voter ID")

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/10/votes",
		strings.NewReader(validVoteJSON()),
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestVoteHandler_Create_DeadlineExceeded(t *testing.T) {
	handler, repo := setupVoteHandlerTest(t)

	repo.createErr = context.DeadlineExceeded

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/10/votes",
		strings.NewReader(validVoteJSON()),
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected status 504, got %d", rec.Code)
	}
}

func TestVoteHandler_Create_RepositoryError(t *testing.T) {
	handler, repo := setupVoteHandlerTest(t)

	repo.createErr = errors.New("database connection failed")

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/products/10/votes",
		strings.NewReader(validVoteJSON()),
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	var response ErrorResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error != "Failed to submit vote" {
		t.Errorf("unexpected error: %s", response.Error)
	}
}
