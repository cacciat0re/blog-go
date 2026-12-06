// Package common 是各层共享的纯数据类型：API 请求/响应的 DTO。
// 它没有任何逻辑，也不依赖其他内部包。
package common

import "time"

// 文章列表的分页约束。
const (
	DefaultArticleListLimit = 10
	MaxArticleListLimit     = 50
)

// ArticleListRequest 是公开文章列表的查询条件，来自 URL 查询参数。
type ArticleListRequest struct {
	Key        string `json:"key"`
	Category   string `json:"category"`
	Tag        string `json:"tag"`
	CategoryID *int64 `json:"category_id,omitempty"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

// ArticleResponse 是一篇文章的公开摘要（按 slug 取）。
type ArticleResponse struct {
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TagResponse 是文章/图片共用的标签。
type TagResponse struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// CategoryResponse 是一个分类。
type CategoryResponse struct {
	ID       int64  `json:"id"`
	Slug     string  `json:"slug"`
	Name     string  `json:"name"`
	ParentID *int64 `json:"parent_id,omitempty"`
}

// ArticleListItemResponse 是文章列表里的一行。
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

// ArticleDetailResponse 是一篇文章的公开详情。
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

// CategoryTreeNode 是分类树的一个节点，按父分类嵌套一层。
type CategoryTreeNode struct {
	ID       int64              `json:"id"`
	Name     string             `json:"name"`
	Slug     string             `json:"slug"`
	Children []CategoryTreeNode `json:"children,omitempty"`
}

// PictureResponse 是画廊里的一张图片。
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
