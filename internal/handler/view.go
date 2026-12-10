package handler

// Handlers for the public HTML pages. The admin JSON API lives in
// article.go.
//
// Style follows email-server-go: everything is parsed and built in place, no
// wrapping helpers.

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"gitlab.arorms.cn/arorms/applications/blog/internal/common"
	"gitlab.arorms.cn/arorms/applications/blog/internal/service"
	"gitlab.arorms.cn/arorms/applications/blog/internal/view"
)

const (
	homeLatest       = 6  // latest articles on the home page: two rows of three cards
	articleListLimit = 10 // articles per list page
	galleryLimit     = 12 // pictures per gallery page
)

type ViewHandler struct {
	articles   service.IArticleService
	categories service.ICategoryService
	pictures   service.IPictureService
}

func NewViewHandler(articles service.IArticleService, categories service.ICategoryService, pictures service.IPictureService) *ViewHandler {
	return &ViewHandler{articles: articles, categories: categories, pictures: pictures}
}

func (h *ViewHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.HomeView)
	r.Get("/about", h.AboutView)
	r.Get("/articles", h.ArticleListView)
	r.Get("/articles/{slug}", h.ArticleDetailView)
	r.Get("/gallery", h.GalleryView)
}

func (h *ViewHandler) HomeView(w http.ResponseWriter, r *http.Request) {
	result, err := h.articles.GetAllPublished(r.Context(), common.ArticleListRequest{Limit: homeLatest})
	if err != nil {
		log.Printf("home: %v", err)
		h.errorView(w, http.StatusInternalServerError)
		return
	}

	var cards []map[string]any
	for i, item := range result.Content {
		card := map[string]any{
			"Index":       fmt.Sprintf("%02d", i+1),
			"DateISO":     item.CreatedAt.UTC().Format(time.RFC3339),
			"DateDisplay": item.CreatedAt.Format("2006年01月02日"),
			"Href":        "/articles/" + item.Slug,
			"Title":       item.Title,
			"Summary":     item.Summary,
		}
		if item.Category != nil {
			card["Category"] = map[string]any{"Label": item.Category.Name}
		}
		cards = append(cards, card)
	}

	if err := view.Execute(w, view.HomeView, map[string]any{"Articles": cards}); err != nil {
		log.Printf("home: render: %v", err)
		h.errorView(w, http.StatusInternalServerError)
	}
}

func (h *ViewHandler) AboutView(w http.ResponseWriter, r *http.Request) {
	if err := view.Execute(w, view.AboutView, nil); err != nil {
		log.Printf("about: render: %v", err)
		h.errorView(w, http.StatusInternalServerError)

	}
}

func (h *ViewHandler) ArticleListView(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	category := r.URL.Query().Get("category")
	tag := r.URL.Query().Get("tag")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	result, err := h.articles.GetAllPublished(r.Context(), common.ArticleListRequest{
		Key:      key,
		Category: category,
		Tag:      tag,
		Limit:    articleListLimit,
		Offset:   (page - 1) * articleListLimit,
	})
	if err != nil {
		log.Printf("articles: %v", err)
		h.errorView(w, http.StatusInternalServerError)
		return
	}

	// Category filter bar.
	filters := []map[string]any{{
		"Label":  "全部",
		"Href":   listURL(1, key, "", tag),
		"Active": category == "",
	}}
	if categories, err := h.categories.List(r.Context()); err != nil {
		log.Printf("articles: categories: %v", err)
	} else {
		for _, c := range categories {
			filters = append(filters, map[string]any{
				"Label":  c.Name,
				"Href":   listURL(1, key, c.Slug, tag),
				"Active": c.Slug == category,
			})
		}
	}

	// Group by creation month. Categories and tags in a row keep the filter parameters.
	var groups []map[string]any
	for i, item := range result.Content {
		label := item.CreatedAt.Format("2006年01月")

		var rows []map[string]any
		if len(groups) > 0 && groups[len(groups)-1]["Label"] == label {
			rows = groups[len(groups)-1]["Items"].([]map[string]any)
		} else {
			groups = append(groups, map[string]any{"Label": label, "Items": rows})
		}

		row := map[string]any{
			"Index":       fmt.Sprintf("%02d", i+1),
			"DateISO":     item.CreatedAt.UTC().Format(time.RFC3339),
			"DateDisplay": item.CreatedAt.Format("2006年01月02日"),
			"Href":        "/articles/" + item.Slug,
			"Title":       item.Title,
			"Summary":     item.Summary,
		}
		if item.Category != nil {
			row["Category"] = map[string]any{
				"Label": item.Category.Name,
				"Href":  listURL(1, key, item.Category.Slug, tag),
			}
		}
		var tags []map[string]any
		for _, t := range item.Tags {
			tags = append(tags, map[string]any{
				"Label":  t.Name,
				"Href":   listURL(1, "", "", t.Slug),
				"Active": t.Slug == tag,
			})
		}
		row["Tags"] = tags

		rows = append(rows, row)
		groups[len(groups)-1]["Items"] = rows
	}

	// Pagination window: two pages on each side of the current one.
	var pagination map[string]any
	if result.TotalPages > 1 {
		pagination = map[string]any{"Page": page, "TotalPages": result.TotalPages}
		if page > 1 {
			pagination["First"] = map[string]any{"Href": listURL(1, key, category, tag)}
			pagination["Prev"] = map[string]any{"Href": listURL(page-1, key, category, tag)}
		}
		if page < result.TotalPages {
			pagination["Next"] = map[string]any{"Href": listURL(page+1, key, category, tag)}
			pagination["Last"] = map[string]any{"Href": listURL(result.TotalPages, key, category, tag)}
		}
		from, to := page-2, page+2
		if from < 1 {
			from = 1
		}
		if to > result.TotalPages {
			to = result.TotalPages
		}
		var pages []map[string]any
		for n := from; n <= to; n++ {
			pages = append(pages, map[string]any{
				"Label":  strconv.Itoa(n),
				"Href":   listURL(n, key, category, tag),
				"Active": n == page,
			})
		}
		pagination["Pages"] = pages
	}

	if err := view.Execute(w, view.ArticleListView, map[string]any{
		"Key":        key,
		"Category":   category,
		"Tag":        tag,
		"HasFilters": key != "" || category != "" || tag != "",
		"Shown":      len(result.Content),
		"Total":      result.Total,
		"Filters":    filters,
		"Groups":     groups,
		"Empty":      len(result.Content) == 0,
		"Pagination": pagination,
	}); err != nil {
		log.Printf("articles: render: %v", err)
		h.errorView(w, http.StatusInternalServerError)
	}
}

func (h *ViewHandler) ArticleDetailView(w http.ResponseWriter, r *http.Request) {
	detail, err := h.articles.GetPublishedDetail(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		if errors.Is(err, service.ErrArticleNotFound) {
			h.errorView(w, http.StatusNotFound)
			return
		}
		log.Printf("article detail: %v", err)
		h.errorView(w, http.StatusInternalServerError)
		return
	}

	var tags []map[string]any
	for _, t := range detail.Tags {
		tags = append(tags, map[string]any{"Label": t.Name, "Href": listURL(1, "", "", t.Slug)})
	}

	data := map[string]any{
		"Title":          detail.Title,
		"Summary":        detail.Summary,
		"Content":        template.HTML(detail.Content), // HTML rendered by the admin side, the only unescaped value on the site
		"DateISO":        detail.CreatedAt.UTC().Format(time.RFC3339),
		"DateDisplay":    detail.CreatedAt.Format("2006年01月02日"),
		"UpdatedISO":     detail.UpdatedAt.UTC().Format(time.RFC3339),
		"UpdatedDisplay": detail.UpdatedAt.Format("2006年01月02日"),
		"BackHref":       "/articles",
		"Tags":           tags,
	}
	if detail.Category != nil {
		data["Category"] = map[string]any{
			"Label": detail.Category.Name,
			"Href":  listURL(1, "", detail.Category.Slug, ""),
		}
	}

	if err := view.Execute(w, view.ArticleDetailView, data); err != nil {
		log.Printf("article detail: render: %v", err)
		h.errorView(w, http.StatusInternalServerError)
	}
}

func (h *ViewHandler) GalleryView(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	result, err := h.pictures.GetGallery(r.Context(), galleryLimit, (page-1)*galleryLimit)
	if err != nil {
		log.Printf("gallery: %v", err)
		h.errorView(w, http.StatusInternalServerError)
		return
	}

	var pictures []map[string]any
	for _, p := range result.Content {
		item := map[string]any{
			"URL":       p.URL,
			"Thumbnail": p.ThumbnailURL,
			"Alt":       p.Alt,
		}
		if t, err := time.Parse(time.RFC3339, p.CreatedAt); err == nil {
			item["DateISO"] = t.UTC().Format(time.RFC3339)
			item["DateShow"] = t.Format("2006年01月02日")
		}
		var tags []map[string]any
		for _, t := range p.Tags {
			tags = append(tags, map[string]any{"Label": t.Name})
		}
		item["Tags"] = tags
		pictures = append(pictures, item)
	}

	var pagination map[string]any
	if result.TotalPages > 1 {
		pagination = map[string]any{"Page": page, "TotalPages": result.TotalPages}
		if page > 1 {
			pagination["First"] = map[string]any{"Href": "/gallery?page=1"}
			pagination["Prev"] = map[string]any{"Href": "/gallery?page=" + strconv.Itoa(page-1)}
		}
		if page < result.TotalPages {
			pagination["Next"] = map[string]any{"Href": "/gallery?page=" + strconv.Itoa(page+1)}
			pagination["Last"] = map[string]any{"Href": "/gallery?page=" + strconv.Itoa(result.TotalPages)}
		}
		from, to := page-2, page+2
		if from < 1 {
			from = 1
		}
		if to > result.TotalPages {
			to = result.TotalPages
		}
		var pages []map[string]any
		for n := from; n <= to; n++ {
			pages = append(pages, map[string]any{
				"Label":  strconv.Itoa(n),
				"Href":   "/gallery?page=" + strconv.Itoa(n),
				"Active": n == page,
			})
		}
		pagination["Pages"] = pages
	}

	if err := view.Execute(w, view.GalleryView, map[string]any{
		"Empty":      len(pictures) == 0,
		"Pictures":   pictures,
		"Pagination": pagination,
	}); err != nil {
		log.Printf("gallery: render: %v", err)
		h.errorView(w, http.StatusInternalServerError)
	}
}

// NotFound is the site-wide 404.
func (h *ViewHandler) NotFound(w http.ResponseWriter, r *http.Request) {
	h.errorView(w, http.StatusNotFound)
}

// errorView renders the error page; if rendering the page itself fails it
// falls back to a plain-text status line.
func (h *ViewHandler) errorView(w http.ResponseWriter, status int) {
	title, message := "出错了", "请求无法处理。"
	if status == http.StatusNotFound {
		title, message = "页面未找到", "你访问的地址在本站不存在。"
	} else if status == http.StatusInternalServerError {
		title, message = "服务器出错", "服务器无法生成这个页面，错误已经记录。"
	}

	w.WriteHeader(status)
	if err := view.Execute(w, view.ErrorView, map[string]any{
		"Status":  status,
		"Title":   title,
		"Message": message,
	}); err != nil {
		log.Printf("render %d error page: %v", status, err)
		http.Error(w, http.StatusText(status), status)
	}
}

// listURL builds an article list URL that keeps the filter parameters
// (key/category/tag).
func listURL(page int, key, category, tag string) string {
	values := url.Values{}
	if key != "" {
		values.Set("key", key)
	}
	if category != "" {
		values.Set("category", category)
	}
	if tag != "" {
		values.Set("tag", tag)
	}
	if page > 1 {
		values.Set("page", strconv.Itoa(page))
	}
	if encoded := values.Encode(); encoded != "" {
		return "/articles?" + encoded
	}
	return "/articles"
}
