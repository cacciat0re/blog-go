package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"gitlab.arorms.cn/arorms/applications/blog/internal/common"
	"gitlab.arorms.cn/arorms/applications/blog/internal/model"
	"gitlab.arorms.cn/arorms/applications/blog/internal/service"
)

type ArticleAPI struct {
	articles service.IArticleService
}

func NewArticleAPI(articles service.IArticleService) *ArticleAPI {
	return &ArticleAPI{articles: articles}
}

func (h *ArticleAPI) RegisterRoutes(r chi.Router) {
	r.Route("/api/articles", func(r chi.Router) {
		r.Get("/", h.GetAllPublished)
		r.Post("/", h.Create)
		r.Get("/{slug}", h.GetPublishedDetail)
		r.Get("/id/{id}", h.GetByID)
	})
	r.Route("/api/admin/articles", func(r chi.Router) {
		r.Get("/", h.List)
	})
}

// GetAllPublished 列出已发布的文章。读操作，筛选条件来自 URL 查询参数。
func (h *ArticleAPI) GetAllPublished(w http.ResponseWriter, r *http.Request) {
	query, err := parseArticleListQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.articles.GetAllPublished(r.Context(), query)
	if err != nil {
		log.Printf("list published articles: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("encode article list: %v", err)
	}
}

// GetPublishedDetail 按 slug 取一篇文章的公开详情。
func (h *ArticleAPI) GetPublishedDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := h.articles.GetPublishedDetail(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		if errors.Is(err, service.ErrArticleNotFound) {
			http.Error(w, "article not found", http.StatusNotFound)
			return
		}
		log.Printf("get article detail: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(detail); err != nil {
		log.Printf("encode article detail: %v", err)
	}
}

// Create 新建一篇文章，正文是 JSON。
func (h *ArticleAPI) Create(w http.ResponseWriter, r *http.Request) {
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

// GetByID 按 id 取一篇文章（后台管理用）。
func (h *ArticleAPI) GetByID(w http.ResponseWriter, r *http.Request) {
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

// List 是后台管理的文章列表：page/size/keyword/status 查询参数。
func (h *ArticleAPI) List(w http.ResponseWriter, r *http.Request) {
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

// parseArticleListQuery 就地解析公开列表的查询参数。
// 非法的数字参数直接报错而不是静默归零——调用方写错了应该立刻看到。
func parseArticleListQuery(r *http.Request) (common.ArticleListRequest, error) {
	values := r.URL.Query()
	query := common.ArticleListRequest{
		Key:      values.Get("key"),
		Category: values.Get("category"),
		Tag:      values.Get("tag"),
	}

	if raw := values.Get("category_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return query, errors.New("invalid category_id")
		}
		query.CategoryID = &id
	}
	if raw := values.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			return query, errors.New("invalid limit")
		}
		query.Limit = limit
	}
	if raw := values.Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil {
			return query, errors.New("invalid offset")
		}
		query.Offset = offset
	}

	// 越界值就地约束，而不是把调用方的错误带进数据库查询。
	if query.Limit <= 0 {
		query.Limit = common.DefaultArticleListLimit
	}
	if query.Limit > common.MaxArticleListLimit {
		query.Limit = common.MaxArticleListLimit
	}
	if query.Offset < 0 {
		query.Offset = 0
	}
	return query, nil
}
