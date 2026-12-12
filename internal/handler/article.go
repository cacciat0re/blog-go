package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"gitlab.arorms.cn/cacc/blog-go/internal/common"
	"gitlab.arorms.cn/cacc/blog-go/internal/model"
	"gitlab.arorms.cn/cacc/blog-go/internal/service"
)

// ArticleHandler is the admin JSON API. The public side serves HTML through the
// view handlers, so these routes are the only JSON surface of the site.

type ArticleHandler struct {
	articles service.IArticleService
}

func NewArticleHandler(articles service.IArticleService) *ArticleHandler {
	return &ArticleHandler{articles: articles}
}

func (h *ArticleHandler) RegisterRoutes(r chi.Router) {
	r.Get("/api/articles", h.List)
	r.Post("/api/articles", h.Create)
	r.Get("/api/articles/{id}", h.GetByID)
	r.Put("/api/articles/{id}", h.Update)
	r.Delete("/api/articles/{id}", h.Delete)
}

// List is the admin article list: page/size/keyword/status query parameters.
func (h *ArticleHandler) List(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()

	page, err := strconv.Atoi(values.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	size, err := strconv.Atoi(values.Get("size"))
	if err != nil || size <= 0 {
		size = common.DefaultArticleListLimit
	}

	summaries, total, err := h.articles.List(r.Context(), page, size, values.Get("keyword"), values.Get("status"))
	if err != nil {
		log.Printf("list articles: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"content": summaries,
		"total":   total,
		"page":    page,
		"size":    size,
	}); err != nil {
		log.Printf("encode admin article list: %v", err)
	}
}

// Create creates an article from a JSON body.
func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.ArticleUpsertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	article, err := h.articles.Create(r.Context(), &req)
	if err != nil {
		log.Printf("create article: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(article); err != nil {
		log.Printf("encode created article %d: %v", article.ID, err)
	}
}

// Update replaces the article with the given id from a JSON body.
func (h *ArticleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid article id", http.StatusBadRequest)
		return
	}

	var req model.ArticleUpsertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	article, err := h.articles.Update(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, service.ErrArticleNotFound) {
			http.Error(w, "article not found", http.StatusNotFound)
			return
		}
		log.Printf("update article %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(article); err != nil {
		log.Printf("encode updated article %d: %v", id, err)
	}
}

// GetByID returns one article.
func (h *ArticleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid article id", http.StatusBadRequest)
		return
	}

	article, err := h.articles.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrArticleNotFound) {
			http.Error(w, "article not found", http.StatusNotFound)
			return
		}
		log.Printf("get article %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(article); err != nil {
		log.Printf("encode article %d: %v", id, err)
	}
}

// Delete removes the article with the given id.
func (h *ArticleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid article id", http.StatusBadRequest)
		return
	}

	if err := h.articles.Delete(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrArticleNotFound) {
			http.Error(w, "article not found", http.StatusNotFound)
			return
		}
		log.Printf("delete article %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
