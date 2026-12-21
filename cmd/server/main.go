package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/cacciat0re/blog-go/internal/auth"
	"github.com/cacciat0re/blog-go/internal/config"
	"github.com/cacciat0re/blog-go/internal/handler"
	"github.com/cacciat0re/blog-go/internal/repository"
	"github.com/cacciat0re/blog-go/internal/scheduler"
	"github.com/cacciat0re/blog-go/internal/service"
	"github.com/cacciat0re/blog-go/internal/storage"
	"github.com/cacciat0re/blog-go/internal/view"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	log.SetOutput(os.Stdout)

	configPath := flag.String("c", "config.yml", "config file path")
	flag.Parse()

	cfg, err := config.Load(*configPath)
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

	verifier, err := auth.NewVerifier(context.Background(), cfg.OIDC.Issuer, cfg.OIDC.Audience)
	if err != nil {
		log.Fatalf("failed to create oidc verifier: %v", err)
	}

	// Repositories → Services → Handlers
	articleService := service.NewArticleService(repository.NewArticleRepository(db))
	categoryService := service.NewCategoryService(repository.NewCategoryRepository(db))
	pictureService := service.NewPictureService(repository.NewPictureRepository(db), store, cfg.MinIO)
	cloudflareStatisticsService := service.NewCloudflareStatisticsService(repository.NewCloudflareTrafficRepository(db), cfg.Cloudflare)

	viewHandler := handler.NewViewHandler(articleService, categoryService, pictureService, cloudflareStatisticsService)
	articleHandler := handler.NewArticleHandler(articleService)
	pictureHandler := handler.NewPictureHandler(pictureService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	statisticsHandler := handler.NewStatisticsHandler(cloudflareStatisticsService)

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

	// Authorized API: the admin JSON surface; the view routes above stay public.
	router.Group(func(r chi.Router) {
		r.Use(auth.Middleware(verifier))
		articleHandler.RegisterRoutes(r)
		pictureHandler.RegisterRoutes(r)
		categoryHandler.RegisterRoutes(r)
		statisticsHandler.RegisterRoutes(r)
	})

	// Site-wide 404 renders the error page.
	router.NotFound(viewHandler.NotFound)

	// Embedded stylesheet, fonts, images, scripts and map geometry. Map paths
	// almost never change, so let browsers keep them across visits; CSS/JS stay
	// uncached because their filenames are not fingerprinted.
	assets := http.StripPrefix("/assets/", http.FileServerFS(view.Assets()))
	router.Handle("/assets/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/map/") {
			w.Header().Set("Cache-Control", "public, max-age=604800")
		}
		assets.ServeHTTP(w, r)
	}))

	go scheduler.RunCloudflareStatistics(cloudflareStatisticsService)

	log.Printf("Server is running on: http://localhost:%d", cfg.Server.Port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Server.Port), router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
