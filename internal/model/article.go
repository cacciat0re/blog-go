package model

import (
	"time"
	"uuid"

	"github.com/lib/pq"

	"github.com/cacciat0re/blog-go/internal/common"
)

const (
	ArticleStatusDraft     = "DRAFT"
	ArticleStatusPublished = "PUBLISHED"
	ArticleStatusArchived  = "ARCHIVED"
)

// Article stores its content directly. The body is kept in both Markdown (the
// editing source) and HTML (what the public pages print).
type Article struct {
	ID              int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	Slug            string         `json:"slug" gorm:"column:slug;size:255;not null;uniqueIndex:uq_article_slug"`
	Status          string         `json:"status" gorm:"column:status;size:20;not null;default:DRAFT;index"`
	Title           string         `json:"title" gorm:"column:title;size:255;not null"`
	Summary         string         `json:"summary" gorm:"column:summary;type:varchar(500);not null"`
	MarkdownContent string         `json:"markdown_content" gorm:"column:markdown_content;type:text;not null"`
	HTMLContent     string         `json:"html_content" gorm:"column:html_content;type:text;not null"`
	CategoryID      *int64         `json:"category_id" gorm:"column:category_id;index"`
	Category        *Category      `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Tags            pq.StringArray `json:"tags" gorm:"type:text[]"`
	AuthorID        uuid.UUID      `json:"author_id" gorm:"column:author_id;"`
	CreatedAt       time.Time      `json:"created_at" gorm:"column:created_at;not null"`
	UpdatedAt       time.Time      `json:"updated_at" gorm:"column:updated_at;not null"`
}

type ArticleSummary struct {
	ID        int64                    `json:"id"`
	Slug      string                   `json:"slug"`
	Title     string                   `json:"title"`
	Summary   string                   `json:"summary"`
	Status    string                   `json:"status"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
	Category  *common.CategoryResponse `json:"category,omitempty"`
	Tags      []string                 `json:"tags"`
}

type ArticleUpsertRequest struct {
	Slug            string   `json:"slug"`
	Title           string   `json:"title"`
	Summary         string   `json:"summary"`
	MarkdownContent string   `json:"content"`
	HTMLContent     string   `json:"html_content"`
	Status          string   `json:"status"`
	CategoryID      *int64   `json:"category_id,omitempty"`
	Tags            []string `json:"tags"`
}

type ArticleQueryRequest struct {
	Key        string `json:"key"`
	Category   string `json:"category"`
	Tag        string `json:"tag"`
	CategoryID *int64 `json:"category_id,omitempty"`
	Status     string `json:"status"`
	PageRequest
}
