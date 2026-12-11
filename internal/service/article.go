package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gitlab.arorms.cn/cacc/blog-go/internal/auth"
	"gitlab.arorms.cn/cacc/blog-go/internal/common"
	"gitlab.arorms.cn/cacc/blog-go/internal/model"
	"gitlab.arorms.cn/cacc/blog-go/internal/repository"
)

var ErrArticleNotFound = errors.New("article not found")

type IArticleService interface {
	List(ctx context.Context, page, size int, keyword, status string) ([]model.ArticleSummary, int64, error)
	Create(ctx context.Context, article *model.ArticleUpsertReq) (model.Article, error)
	Update(ctx context.Context, id int64, article *model.ArticleUpsertReq) (model.Article, error)
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (model.Article, error)
	GetAllPublished(ctx context.Context, query common.ArticleListRequest) (model.PageResponse[common.ArticleListItemResponse], error)
	GetPublishedDetail(ctx context.Context, slug string) (common.ArticleDetailResponse, error)
}

type ArticleService struct {
	repository repository.IArticleRepository
}

func NewArticleService(repo repository.IArticleRepository) IArticleService {
	return &ArticleService{repository: repo}
}

func (s *ArticleService) List(ctx context.Context, page, size int, keyword, status string) ([]model.ArticleSummary, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	return s.repository.List(ctx, page, size, keyword, status)
}

func (s *ArticleService) Create(ctx context.Context, article *model.ArticleUpsertReq) (model.Article, error) {
	article.Status = strings.ToUpper(strings.TrimSpace(article.Status))
	if article.Status == "" {
		article.Status = model.ArticleStatusDraft
	}

	principal, _ := auth.PrincipalFromContext(ctx)
	created, err := s.repository.Create(ctx, article, principal.Subject)
	if err != nil {
		return model.Article{}, fmt.Errorf("create article: %w", err)
	}
	return created, nil
}

func (s *ArticleService) Update(ctx context.Context, id int64, article *model.ArticleUpsertReq) (model.Article, error) {
	article.Status = strings.ToUpper(strings.TrimSpace(article.Status))
	if article.Status == "" {
		article.Status = model.ArticleStatusDraft
	}

	updated, err := s.repository.Update(ctx, id, article)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Article{}, ErrArticleNotFound
		}
		return model.Article{}, fmt.Errorf("update article %d: %w", id, err)
	}
	return updated, nil
}

func (s *ArticleService) Delete(ctx context.Context, id int64) error {
	err := s.repository.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrArticleNotFound
		}
		return fmt.Errorf("delete article %d: %w", id, err)
	}
	return nil
}

func (s *ArticleService) GetByID(ctx context.Context, id int64) (model.Article, error) {
	article, err := s.repository.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Article{}, ErrArticleNotFound
	}
	if err != nil {
		return model.Article{}, fmt.Errorf("get article %d: %w", id, err)
	}
	return article, nil
}

func (s *ArticleService) GetPublishedDetail(ctx context.Context, slug string) (common.ArticleDetailResponse, error) {
	response, err := s.repository.FindPublishedDetail(ctx, slug)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return common.ArticleDetailResponse{}, ErrArticleNotFound
		}
		return common.ArticleDetailResponse{}, fmt.Errorf("find published article detail %q: %w", slug, err)
	}
	if response.Category != nil && response.Category.Name == "" {
		response.Category.Name = response.Category.Slug
	}
	return response, nil
}

func (s *ArticleService) GetAllPublished(ctx context.Context, query common.ArticleListRequest) (model.PageResponse[common.ArticleListItemResponse], error) {
	//query = normalizeArticleListRequest(query)

	items, total, err := s.repository.FindPublished(ctx, query)
	if err != nil {
		return model.PageResponse[common.ArticleListItemResponse]{}, fmt.Errorf("list published articles: %w", err)
	}
	for i := range items {
		if items[i].Category != nil && items[i].Category.Name == "" {
			items[i].Category.Name = items[i].Category.Slug
		}
	}

	totalPages := int((total + int64(query.Limit) - 1) / int64(query.Limit))

	return model.PageResponse[common.ArticleListItemResponse]{
		Content:    items,
		Total:      total,
		Limit:      query.Limit,
		Offset:     query.Offset,
		TotalPages: totalPages,
		HasNext:    int64(query.Offset+len(items)) < total,
	}, nil
}

//func (s *ArticleService) GetLatest(ctx context.Context, num int)

//func normalizeArticleListRequest(query common.ArticleListRequest) common.ArticleListRequest {
//	query.Key = strings.TrimSpace(query.Key)
//	query.Category = strings.TrimSpace(query.Category)
//	query.Tag = strings.TrimSpace(query.Tag)
//	if query.Limit <= 0 {
//		query.Limit = common.DefaultArticleListLimit
//	}
//	if query.Limit > common.MaxArticleListLimit {
//		query.Limit = common.MaxArticleListLimit
//	}
//	if query.Offset < 0 {
//		query.Offset = 0
//	}
//	return query
//}
