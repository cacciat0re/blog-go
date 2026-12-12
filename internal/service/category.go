package service

import (
	"context"
	"fmt"
	"strings"

	"gitlab.arorms.cn/cacc/blog-go/internal/common"
	"gitlab.arorms.cn/cacc/blog-go/internal/model"
	"gitlab.arorms.cn/cacc/blog-go/internal/repository"
)

type ICategoryService interface {
	List(ctx context.Context) ([]common.CategoryResponse, error)
	Create(ctx context.Context, req *model.CategoryUpsertReq) (model.Category, error)
	Update(ctx context.Context, id int64, req *model.CategoryUpsertReq) (model.Category, error)
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (model.Category, error)
}

type CategoryService struct {
	repository repository.ICategoryRepository
}

func NewCategoryService(repo repository.ICategoryRepository) ICategoryService {
	return &CategoryService{repository: repo}
}

func (s *CategoryService) List(ctx context.Context) ([]common.CategoryResponse, error) {
	items, err := s.repository.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	for i := range items {
		if items[i].Name == "" {
			items[i].Name = items[i].Slug
		}
	}
	return items, nil
}

func (s *CategoryService) Create(ctx context.Context, req *model.CategoryUpsertReq) (model.Category, error) {
	req.Slug = strings.TrimSpace(req.Slug)
	req.Name = strings.TrimSpace(req.Name)

	created, err := s.repository.Create(ctx, req)
	if err != nil {
		return model.Category{}, fmt.Errorf("create category: %w", err)
	}
	return created, nil
}

func (s *CategoryService) Update(ctx context.Context, id int64, req *model.CategoryUpsertReq) (model.Category, error) {
	req.Slug = strings.TrimSpace(req.Slug)
	req.Name = strings.TrimSpace(req.Name)

	updated, err := s.repository.Update(ctx, id, req)
	if err != nil {
		return model.Category{}, fmt.Errorf("update category %d: %w", id, err)
	}
	return updated, nil
}

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	err := s.repository.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("delete category %d: %w", id, err)
	}
	return nil
}

func (s *CategoryService) GetByID(ctx context.Context, id int64) (model.Category, error) {
	category, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return model.Category{}, fmt.Errorf("get category %d: %w", id, err)
	}
	return category, nil
}