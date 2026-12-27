package routes

import (
	"net/http"

	"launchbd/internal/handler"
	"launchbd/internal/middleware"
)

func Setup(
	categoryHandler *handler.CategoryHandler,
	productHandler *handler.ProductHandler,
	voteHandler *handler.VoteHandler,
	uploadHandler *handler.UploadHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"LaunchBD API"}`))
	})

	mux.HandleFunc("GET /api/v1/categories", categoryHandler.GetAll)
	mux.HandleFunc("POST /api/v1/products", productHandler.Create)
	mux.HandleFunc("GET /api/v1/products/{slug}", productHandler.GetBySlug)
	mux.HandleFunc("GET /api/v1/products", productHandler.List)
	mux.HandleFunc("POST /api/v1/products/{id}/votes", voteHandler.Create)
	mux.HandleFunc("GET /api/v1/leaderboard", productHandler.Leaderboard)
	mux.HandleFunc("GET /api/v1/products/search", productHandler.Search)
	mux.HandleFunc("POST /api/v1/uploads/product-image", uploadHandler.UploadProductImage)

	return middleware.Recovery(
		middleware.Logger(
			middleware.CORS(
				middleware.RateLimit(mux),
			),
		),
	)
}
