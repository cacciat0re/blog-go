package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"gitlab.arorms.cn/cacc/blog-go/internal/model"
	"gitlab.arorms.cn/cacc/blog-go/internal/repository"
	"gitlab.arorms.cn/cacc/blog-go/internal/service"
)

// CategoryHandler is the category JSON API, mounted on the OIDC-protected group.

type CategoryHandler struct {
	categories service.ICategoryService
}

func NewCategoryHandler(categories service.ICategoryService) *CategoryHandler {
	return &CategoryHandler{categories: categories}
}

func (h *CategoryHandler) RegisterRoutes(r chi.Router) {
	r.Get("/api/categories", h.List)
	r.Post("/api/categories", h.Create)
	r.Get("/api/categories/{id}", h.GetByID)
	r.Put("/api/categories/{id}", h.Update)
	r.Delete("/api/categories/{id}", h.Delete)
}

// List is the flat category list; the set is small so there is no pagination.
func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.categories.List(r.Context())
	if err != nil {
		log.Printf("list categories: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		log.Printf("encode category list: %v", err)
	}
}

// Create creates a category from a JSON body. A duplicate slug trips
// uq_categories_slug (23505) and a missing parent trips the parent_id
// foreign key (23503).
func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CategoryUpsertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Slug) == "" {
		http.Error(w, "slug is required", http.StatusBadRequest)
		return
	}

	category, err := h.categories.Create(r.Context(), &req)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				http.Error(w, "category slug already exists", http.StatusConflict)
				return
			case "23503":
				http.Error(w, "parent category not found", http.StatusBadRequest)
				return
			}
		}
		log.Printf("create category: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(category); err != nil {
		log.Printf("encode created category %d: %v", category.ID, err)
	}
}

// GetByID returns one category.
func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid category id", http.StatusBadRequest)
		return
	}

	category, err := h.categories.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "category not found", http.StatusNotFound)
			return
		}
		log.Printf("get category %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(category); err != nil {
		log.Printf("encode category %d: %v", id, err)
	}
}

// Update replaces the category with the given id from a JSON body. A
// category cannot become its own parent; other error sources are the same
// as on create plus the missing target row.
func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid category id", http.StatusBadRequest)
		return
	}

	var req model.CategoryUpsertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Slug) == "" {
		http.Error(w, "slug is required", http.StatusBadRequest)
		return
	}
	if req.ParentID != nil && *req.ParentID == id {
		http.Error(w, "category cannot be its own parent", http.StatusBadRequest)
		return
	}

	category, err := h.categories.Update(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "category not found", http.StatusNotFound)
			return
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				http.Error(w, "category slug already exists", http.StatusConflict)
				return
			case "23503":
				http.Error(w, "parent category not found", http.StatusBadRequest)
				return
			}
		}
		log.Printf("update category %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(category); err != nil {
		log.Printf("encode updated category %d: %v", id, err)
	}
}

// Delete removes the category with the given id. Children are promoted to
// top-level first; articles are detached by the ON DELETE SET NULL key.
func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid category id", http.StatusBadRequest)
		return
	}

	if err := h.categories.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "category not found", http.StatusNotFound)
			return
		}
		log.Printf("delete category %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
