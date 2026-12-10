// Package common holds the plain data types shared by all layers: DTOs for
// API requests and responses. It carries no logic and depends on no other
// internal package.
package common

import "time"

// Pagination constraints for the article list.
const (
	DefaultArticleListLimit = 10
	MaxArticleListLimit     = 50
)

// ArticleListRequest is the query for the public article list, filled from
// URL query parameters.
type ArticleListRequest struct {
	Key        string `json:"key"`
	Category   string `json:"category"`
	Tag        string `json:"tag"`
	CategoryID *int64 `json:"category_id,omitempty"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

// TagResponse is a tag shared by articles and pictures.
type TagResponse struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// CategoryResponse is a single category.
type CategoryResponse struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id,omitempty"`
}

// ArticleListItemResponse is one row in the article list.
type ArticleListItemResponse struct {
	ID        int64             `json:"id"`
	Slug      string            `json:"slug"`
	Title     string            `json:"title"`
	Summary   string            `json:"summary"`
	Status    string            `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	Category  *CategoryResponse `json:"category,omitempty"`
	Tags      []TagResponse     `json:"tags"`
}

// ArticleDetailResponse is the public detail of a single article.
type ArticleDetailResponse struct {
	ID        int64             `json:"id"`
	Slug      string            `json:"slug"`
	Title     string            `json:"title"`
	Summary   string            `json:"summary"`
	Content   string            `json:"content"`
	Status    string            `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	Category  *CategoryResponse `json:"category,omitempty"`
	Tags      []TagResponse     `json:"tags"`
}

// PictureResponse is one picture in the gallery.
type PictureResponse struct {
	ID               int64         `json:"id"`
	Filename         string        `json:"filename"`
	OriginalFilename string        `json:"original_filename"`
	MimeType         string        `json:"mime_type"`
	Size             int64         `json:"size"`
	URL              string        `json:"url"`
	ThumbnailURL     string        `json:"thumbnail_url,omitempty"`
	Alt              string        `json:"alt,omitempty"`
	ShowInGallery    bool          `json:"show_in_gallery"`
	Tags             []TagResponse `json:"tags"`
	CreatedAt        string        `json:"created_at"`
}
