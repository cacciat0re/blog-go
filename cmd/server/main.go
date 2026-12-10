package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"gitlab.arorms.cn/arorms/applications/blog/internal/config"
	"gitlab.arorms.cn/arorms/applications/blog/internal/handler"
	"gitlab.arorms.cn/arorms/applications/blog/internal/repository"
	"gitlab.arorms.cn/arorms/applications/blog/internal/service"
	"gitlab.arorms.cn/arorms/applications/blog/internal/storage"
	"gitlab.arorms.cn/arorms/applications/blog/internal/view"
)

func main() {
	log.SetOutput(os.Stdout)

	cfg, err := config.Load("config.yml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := repository.Connect(cfg.DB)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	store, err := storage.NewMinIOStore(cfg.MinIO)
	if err != nil {
		log.Fatalf("failed to create minio store: %v", err)
	}

	// Repositories → Services → Handlers
	articleService := service.NewArticleService(repository.NewArticleRepository(db))
	categoryService := service.NewCategoryService(repository.NewCategoryRepository(db))
	pictureService := service.NewPictureService(repository.NewPictureRepository(db), store, cfg.MinIO)

	viewHandler := handler.NewViewHandler(articleService, categoryService, pictureService)
	articleAPI := handler.NewArticleAPI(articleService)
	pictureAPI := handler.NewPictureAPI(pictureService)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: cfg.CORS.AllowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
		MaxAge:         300,
	}))

	viewHandler.RegisterRoutes(router)
	articleAPI.RegisterRoutes(router)
	pictureAPI.RegisterRoutes(router)

	// Site-wide 404 renders the error page.
	router.NotFound(viewHandler.NotFound)

	// Embedded stylesheet, fonts and images.
	router.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServerFS(view.Assets())))

	log.Printf("Server is running on: http://localhost:%d", cfg.Server.Port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Server.Port), router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
