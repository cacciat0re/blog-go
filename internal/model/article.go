package model

import "time"

const (
	ArticleStatusDraft     = "DRAFT"
	ArticleStatusPublished = "PUBLISHED"
	ArticleStatusArchived  = "ARCHIVED"
)

// Article stores its content directly. The body is kept in both Markdown (the
// editing source) and HTML (what the public pages print).
type Article struct {
	ID              int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Slug            string    `json:"slug" gorm:"column:slug;size:255;not null;uniqueIndex:uq_article_slug"`
	Status          string    `json:"status" gorm:"column:status;size:20;not null;default:DRAFT;index"`
	Title           string    `json:"title" gorm:"column:title;size:255;not null"`
	Summary         string    `json:"summary" gorm:"column:summary;type:varchar(500);not null"`
	MarkdownContent string    `json:"markdown_content" gorm:"column:markdown_content;type:text;not null"`
	HTMLContent     string    `json:"html_content" gorm:"column:html_content;type:text;not null"`
	CategoryID      *int64    `json:"category_id" gorm:"column:category_id;index"`
	Category        *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at;not null"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"column:updated_at;not null"`
}

// Note: tags are not a column of the articles table. They live in the two
// link tables tags + article_tags (see migrations/000002). The Tags field of a
// request only feeds the link tables.

type ArticleSummary struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
	Category  *Category `json:"category,omitempty" gorm:"-"`
	Tags      []string  `json:"tags" gorm:"-"`
}

type ArticleUpsertReq struct {
	Slug            string `json:"slug"`
	Title           string `json:"title"`
	Summary         string `json:"summary"`
	MarkdownContent string `json:"content"`
	HTMLContent     string `json:"html_content"`
	Status          string `json:"status"`
	CategoryID      *int64 `json:"category_id,omitempty"`
	Tags            []string
}
