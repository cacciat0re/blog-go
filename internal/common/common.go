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

// CategoryResponse is a single category.
type CategoryResponse struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id,omitempty"`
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
	Tags      []string          `json:"tags"`
}
