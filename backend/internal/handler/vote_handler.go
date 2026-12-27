package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"launchbd/internal/repository"
	"launchbd/internal/service"
)

type VoteHandler struct {
	Service *service.VoteService
}

func NewVoteHandler(s *service.VoteService) *VoteHandler {
	return &VoteHandler{Service: s}
}

type createVoteRequest struct {
	VoterID string `json:"voter_id"`
}

func (h *VoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || productID <= 0 {
		ErrorJSON(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)

	var req createVoteRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		ErrorJSON(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	if strings.TrimSpace(req.VoterID) == "" {
		ErrorJSON(w, http.StatusBadRequest, "voter_id is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vote, err := h.Service.Create(ctx, productID, req.VoterID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrAlreadyVoted):
			ErrorJSON(w, http.StatusConflict, "You have already voted for this product")
		case errors.Is(err, repository.ErrProductNotFound):
			ErrorJSON(w, http.StatusNotFound, "Product not found")
		case strings.Contains(err.Error(), "invalid"):
			ErrorJSON(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, context.DeadlineExceeded):
			ErrorJSON(w, http.StatusGatewayTimeout, "Request timed out")
		default:
			ErrorJSON(w, http.StatusInternalServerError, "Failed to submit vote")
		}
		return
	}

	JSONResponse(w, http.StatusCreated, map[string]any{
		"message": "Vote submitted successfully",
		"data":    vote,
	})
}
