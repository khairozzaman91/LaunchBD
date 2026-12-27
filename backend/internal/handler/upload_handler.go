package handler

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"strings"

	"launchbd/internal/storage"
)

const maxImageSize = 5 << 20 // 2 MB

type UploadHandler struct {
	Storage *storage.SupabaseStorage
}

func NewUploadHandler(s *storage.SupabaseStorage) *UploadHandler {
	return &UploadHandler{
		Storage: s,
	}
}

func (h *UploadHandler) UploadProductImage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImageSize)

	if err := r.ParseMultipartForm(maxImageSize); err != nil {
		ErrorJSON(w, http.StatusBadRequest, "Image must be smaller than 2 MB")
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		ErrorJSON(w, http.StatusBadRequest, "Image file is required")
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil {
		ErrorJSON(w, http.StatusBadRequest, "Could not read image")
		return
	}

	if len(fileBytes) == 0 || len(fileBytes) > maxImageSize {
		ErrorJSON(w, http.StatusBadRequest, "Invalid image size")
		return
	}

	contentType := http.DetectContentType(fileBytes)

	extensions := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}

	extension, ok := extensions[contentType]
	if !ok {
		ErrorJSON(w, http.StatusBadRequest, "Only JPEG, PNG and WebP images are allowed")
		return
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		ErrorJSON(w, http.StatusInternalServerError, "Could not generate image name")
		return
	}

	fileName := hex.EncodeToString(randomBytes) + extension

	publicURL, err := h.Storage.Upload(
		fileName,
		contentType,
		strings.NewReader(string(fileBytes)),
	)
	if err != nil {
		ErrorJSON(w, http.StatusBadGateway, "Image upload failed")
		return
	}

	JSONResponse(w, http.StatusCreated, map[string]any{
		"message": "Image uploaded successfully",
		"data": map[string]string{
			"image_url": publicURL,
		},
	})
}
