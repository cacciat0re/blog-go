package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"gitlab.arorms.cn/arorms/applications/blog/internal/common"
	"gitlab.arorms.cn/arorms/applications/blog/internal/model"
)

var ErrNotFound = errors.New("record not found")

type IArticleRepository interface {
	List(ctx context.Context, page, size int, keyword, status string) ([]model.ArticleSummary, int64, error)
	Create(ctx context.Context, article *model.ArticleUpsertReq) (model.Article, error)
	Update(ctx context.Context, id int64, article *model.ArticleUpsertReq) (model.Article, error)
	Delete(ctx context.Context, id int64) error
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

func (r *ArticleRepository) Create(ctx context.Context, req *model.ArticleUpsertReq) (model.Article, error) {
	article := model.Article{
		Slug:            req.Slug,
		Status:          req.Status,
		Title:           req.Title,
		Summary:         req.Summary,
		MarkdownContent: req.MarkdownContent,
		HTMLContent:     req.HTMLContent,
		CategoryID:      req.CategoryID,
	}
	if err := r.db.WithContext(ctx).Omit("Category").Create(&article).Error; err != nil {
		return model.Article{}, err
	}
	if err := r.attachTags(ctx, article.ID, req.Tags); err != nil {
		return model.Article{}, err
	}
	return article, nil
}

// attachTags writes the request's tags into the tags + article_tags link
// tables: each tag is upserted by slug (lowercased) and then linked to the
// article; duplicate links are rejected by the composite primary key.
func (r *ArticleRepository) attachTags(ctx context.Context, articleID int64, tags []string) error {
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}

		var tagID int64
		err := r.db.WithContext(ctx).Raw(`
			INSERT INTO tags (slug, name) VALUES (lower(?), ?)
			ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
			RETURNING id`, tag, tag).Scan(&tagID).Error
		if err != nil {
			return fmt.Errorf("upsert tag %q: %w", tag, err)
		}

		if err := r.db.WithContext(ctx).Exec(
			`INSERT INTO article_tags (article_id, tag_id) VALUES (?, ?) ON CONFLICT DO NOTHING`,
			articleID, tagID).Error; err != nil {
			return fmt.Errorf("link tag %q to article %d: %w", tag, articleID, err)
		}
	}
	return nil
}

// Update writes the request fields onto the article with the given id and
// replaces its tag links.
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
	if err := r.db.WithContext(ctx).Omit("Category").Save(&article).Error; err != nil {
		return model.Article{}, err
	}

	if err := r.db.WithContext(ctx).Exec(`DELETE FROM article_tags WHERE article_id = ?`, article.ID).Error; err != nil {
		return model.Article{}, fmt.Errorf("unlink tags of article %d: %w", article.ID, err)
	}
	if err := r.attachTags(ctx, article.ID, req.Tags); err != nil {
		return model.Article{}, err
	}
	return article, nil
}

// Delete removes an article together with its tag links.
func (r *ArticleRepository) Delete(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Exec(`DELETE FROM article_tags WHERE article_id = ?`, id).Error; err != nil {
		return fmt.Errorf("unlink tags of article %d: %w", id, err)
	}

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

	tagsByArticle, err := r.findTagsByArticleIDs(ctx, []int64{row.ID})
	if err != nil {
		return common.ArticleDetailResponse{}, err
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
		Tags:      tagsByArticle[row.ID],
	}
	if response.Tags == nil {
		response.Tags = []common.TagResponse{}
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
		db = db.Where(`EXISTS (
			SELECT 1 FROM article_tags AS art
			JOIN tags AS t ON t.id = art.tag_id
			WHERE art.article_id = articles.id AND t.slug = ?)`, query.Tag)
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
	if len(rows) == 0 {
		return items, total, nil
	}

	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	tagsByArticle, err := r.findTagsByArticleIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	for _, row := range rows {
		item := common.ArticleListItemResponse{
			ID:        row.ID,
			Slug:      row.Slug,
			Title:     row.Title,
			Summary:   row.Summary,
			Status:    row.Status,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
			Tags:      tagsByArticle[row.ID],
		}
		if item.Tags == nil {
			item.Tags = []common.TagResponse{}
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

func (r *ArticleRepository) findTagsByArticleIDs(ctx context.Context, articleIDs []int64) (map[int64][]common.TagResponse, error) {
	type tagRow struct {
		ArticleID int64
		ID        int64
		Slug      string
		Name      string
	}

	var rows []tagRow
	err := r.db.WithContext(ctx).
		Table("article_tags AS art").
		Select("art.article_id, t.id, t.slug, t.name").
		Joins("JOIN tags AS t ON t.id = art.tag_id").
		Where("art.article_id IN ?", articleIDs).
		Order("t.name ASC").
		Order("t.slug ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make(map[int64][]common.TagResponse, len(articleIDs))
	for _, row := range rows {
		result[row.ArticleID] = append(result[row.ArticleID], common.TagResponse{
			ID:   row.ID,
			Slug: row.Slug,
			Name: row.Name,
		})
	}
	return result, nil
}
