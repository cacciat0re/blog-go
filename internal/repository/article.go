package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"uuid"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"gitlab.arorms.cn/cacc/blog-go/internal/common"
	"gitlab.arorms.cn/cacc/blog-go/internal/model"
)

var ErrNotFound = errors.New("record not found")

type IArticleRepository interface {
	List(ctx context.Context, page, size int, keyword, status string) ([]model.ArticleSummary, int64, error)
	Create(ctx context.Context, article *model.ArticleUpsertReq, authorID uuid.UUID) (model.Article, error)
	Update(ctx context.Context, id int64, article *model.ArticleUpsertReq) (model.Article, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (model.Article, error)
	FindPublished(ctx context.Context, query common.ArticleListRequest) ([]common.ArticleListItemResponse, int64, error)
	FindPublishedDetail(ctx context.Context, slug string) (common.ArticleDetailResponse, error)
}

type ArticleRepository struct {
	db *gorm.DB
}

var _ IArticleRepository = (*ArticleRepository)(nil)

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// listQuery builds the shared FROM/WHERE conditions of the admin list. Count
// and Scan each call it once: the same statement must not be reused because
// Count rewrites it.
func (r *ArticleRepository) listQuery(ctx context.Context, keyword, status string) *gorm.DB {
	db := r.db.WithContext(ctx).Model(&model.Article{}).Table("articles")
	if keyword != "" {
		pattern := "%" + escapeLike(keyword) + "%"
		db = db.Where("title ILIKE ? OR markdown_content ILIKE ? OR summary ILIKE ?", pattern, pattern, pattern)
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}
	return db
}

func (r *ArticleRepository) List(ctx context.Context, page, size int, keyword, status string) ([]model.ArticleSummary, int64, error) {
	var total int64
	if err := r.listQuery(ctx, keyword, status).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var summaries []model.ArticleSummary
	if err := r.listQuery(ctx, keyword, status).
		Order("updated_at desc").
		Offset((page - 1) * size).
		Limit(size).
		Scan(&summaries).Error; err != nil {
		return nil, 0, err
	}

	return summaries, total, nil
}

func (r *ArticleRepository) Create(ctx context.Context, req *model.ArticleUpsertReq, authorID uuid.UUID) (model.Article, error) {
	article := model.Article{
		Slug:            req.Slug,
		Status:          req.Status,
		Title:           req.Title,
		Summary:         req.Summary,
		MarkdownContent: req.MarkdownContent,
		HTMLContent:     req.HTMLContent,
		CategoryID:      req.CategoryID,
		AuthorID:        authorID,
		Tags:            req.Tags,
	}
	if err := r.db.WithContext(ctx).Omit("Category").Create(&article).Error; err != nil {
		return model.Article{}, err
	}
	return article, nil
}


func (r *ArticleRepository) Update(ctx context.Context, id int64, req *model.ArticleUpsertReq) (model.Article, error) {
	var article model.Article
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Article{}, ErrNotFound
	}
	if err != nil {
		return model.Article{}, err
	}

	article.Slug = req.Slug
	article.Status = req.Status
	article.Title = req.Title
	article.Summary = req.Summary
	article.MarkdownContent = req.MarkdownContent
	article.HTMLContent = req.HTMLContent
	article.CategoryID = req.CategoryID
	article.Tags = req.Tags
	if err := r.db.WithContext(ctx).Omit("Category").Save(&article).Error; err != nil {
		return model.Article{}, err
	}
	return article, nil
}

// FindByID loads one article by primary key.
func (r *ArticleRepository) FindByID(ctx context.Context, id int64) (model.Article, error) {
	var article model.Article
	err := r.db.WithContext(ctx).First(&article, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Article{}, ErrNotFound
	}
	if err != nil {
		return model.Article{}, err
	}
	return article, nil
}

// Delete removes the article with the given id.
func (r *ArticleRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&model.Article{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

type articleDetailRow struct {
	ID               int64
	Slug             string
	Title            string
	Summary          string
	Content          string
	Status           string
	Tags             pq.StringArray `gorm:"type:text[]"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CategoryID       *int64
	CategorySlug     *string
	CategoryName     *string
	CategoryParentID *int64
}

// FindPublishedDetail loads one published article with the facets the public
// detail page shows.
func (r *ArticleRepository) FindPublishedDetail(ctx context.Context, slug string) (common.ArticleDetailResponse, error) {
	var row articleDetailRow
	result := r.db.WithContext(ctx).
		Table("articles").
		Select(`articles.id,
			articles.slug,
			articles.status,
			articles.title,
			articles.summary,
			articles.html_content AS content,
			articles.tags,
			articles.created_at,
			articles.updated_at,
			c.id AS category_id,
			c.slug AS category_slug,
			c.name AS category_name,
			c.parent_id AS category_parent_id`).
		Joins("LEFT JOIN categories AS c ON c.id = articles.category_id").
		Where("articles.status = ? AND articles.slug = ?", model.ArticleStatusPublished, slug).
		Scan(&row)
	if result.Error != nil {
		return common.ArticleDetailResponse{}, result.Error
	}
	if result.RowsAffected == 0 {
		return common.ArticleDetailResponse{}, ErrNotFound
	}

	response := common.ArticleDetailResponse{
		ID:        row.ID,
		Slug:      row.Slug,
		Title:     row.Title,
		Summary:   row.Summary,
		Content:   row.Content,
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		Tags:      row.Tags,
	}
	if response.Tags == nil {
		response.Tags = []string{}
	}
	if row.CategoryID != nil {
		category := &common.CategoryResponse{ParentID: row.CategoryParentID}
		if row.CategorySlug != nil {
			category.Slug = *row.CategorySlug
		}
		if row.CategoryName != nil {
			category.Name = *row.CategoryName
		}
		response.Category = category
	}
	return response, nil
}

type articleListRow struct {
	ID               int64
	Slug             string
	Title            string
	Summary          string
	Status           string
	Tags             pq.StringArray `gorm:"type:text[]"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CategoryID       *int64
	CategorySlug     *string
	CategoryName     *string
	CategoryParentID *int64
}

// publishedArticlesQuery builds the shared FROM/WHERE conditions. It must not
// carry Select/Order/Limit/Offset because Count reuses it.
func (r *ArticleRepository) publishedArticlesQuery(ctx context.Context, query common.ArticleListRequest) *gorm.DB {
	db := r.db.WithContext(ctx).
		Model(&model.Article{}).
		Joins("LEFT JOIN categories AS c ON c.id = articles.category_id").
		Where("articles.status = ?", model.ArticleStatusPublished)

	if query.Key != "" {
		pattern := "%" + escapeLike(query.Key) + "%"
		db = db.Where(`(articles.title ILIKE ? ESCAPE '\' OR articles.summary ILIKE ? ESCAPE '\' OR articles.markdown_content ILIKE ? ESCAPE '\')`,
			pattern, pattern, pattern)
	}
	if query.Category != "" {
		db = db.Where("c.slug = ?", query.Category)
	}
	if query.CategoryID != nil {
		db = db.Where("articles.category_id = ?", *query.CategoryID)
	}
	if query.Tag != "" {
		db = db.Where("? = ANY(articles.tags)", query.Tag)
	}
	return db
}

func (r *ArticleRepository) FindPublished(ctx context.Context, query common.ArticleListRequest) ([]common.ArticleListItemResponse, int64, error) {
	var total int64
	if err := r.publishedArticlesQuery(ctx, query).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []articleListRow
	err := r.publishedArticlesQuery(ctx, query).
		Select(`articles.id,
			articles.slug,
			articles.title,
			articles.summary,
			articles.status,
			articles.tags,
			articles.created_at,
			articles.updated_at,
			c.id AS category_id,
			c.slug AS category_slug,
			c.name AS category_name,
			c.parent_id AS category_parent_id`).
		Order("articles.created_at DESC NULLS LAST").
		Order("articles.id DESC").
		Offset(query.Offset).
		Limit(query.Limit).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]common.ArticleListItemResponse, 0, len(rows))
	for _, row := range rows {
		item := common.ArticleListItemResponse{
			ID:        row.ID,
			Slug:      row.Slug,
			Title:     row.Title,
			Summary:   row.Summary,
			Status:    row.Status,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
			Tags:      row.Tags,
		}
		if item.Tags == nil {
			item.Tags = []string{}
		}
		if row.CategoryID != nil {
			category := &common.CategoryResponse{ParentID: row.CategoryParentID}
			if row.CategorySlug != nil {
				category.Slug = *row.CategorySlug
			}
			if row.CategoryName != nil {
				category.Name = *row.CategoryName
			}
			item.Category = category
		}
		items = append(items, item)
	}
	return items, total, nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func escapeLike(value string) string {
	return likeEscaper.Replace(value)
}
