package storage

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type SupabaseStorage struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func NewSupabaseStorage(baseURL, apiKey string) *SupabaseStorage {
	return &SupabaseStorage{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (s *SupabaseStorage) Upload(
	fileName string,
	contentType string,
	file io.Reader,
) (string, error) {
	if s.BaseURL == "" || s.APIKey == "" {
		return "", fmt.Errorf("supabase storage configuration is missing")
	}

	fileURL := fmt.Sprintf(
		"%s/storage/v1/object/product-images/%s",
		s.BaseURL,
		fileName,
	)

	body, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read image: %w", err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		fileURL,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create upload request: %w", err)
	}

	req.Header.Set("apikey", s.APIKey)
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", "false")

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("supabase upload failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf(
			"supabase upload returned status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	publicURL := fmt.Sprintf(
		"%s/storage/v1/object/public/product-images/%s",
		s.BaseURL,
		fileName,
	)

	return publicURL, nil
}
