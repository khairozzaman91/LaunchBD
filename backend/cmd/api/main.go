package main

import (
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"

	"launchbd/config"
	"launchbd/database"
	"launchbd/internal/handler"
	"launchbd/internal/repository"
	"launchbd/internal/routes"
	"launchbd/internal/service"
	"launchbd/internal/storage"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	log.Println("Database migrations completed successfully")

	// Repositories
	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	voteRepo := repository.NewVoteRepository(db)

	// Services
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo)
	voteService := service.NewVoteService(voteRepo)

	// Supabase Storage
	supabaseStorage := storage.NewSupabaseStorage(
		cfg.SupabaseURL,
		cfg.SupabaseSecretKey,
	)

	// Handlers
	categoryHandler := handler.NewCategoryHandler(categoryService)
	productHandler := handler.NewProductHandler(productService)
	voteHandler := handler.NewVoteHandler(voteService)
	uploadHandler := handler.NewUploadHandler(supabaseStorage)

	// HTTP Server

	server := &http.Server{
		Addr: cfg.Address,
		Handler: routes.Setup(
			categoryHandler,
			productHandler,
			voteHandler,
			uploadHandler,
		),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("LaunchBD API starting on %s", cfg.Address)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped: %v", err)
	}
}
