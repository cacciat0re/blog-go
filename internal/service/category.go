package service

import (
	"context"
	"fmt"

	"gitlab.arorms.cn/arorms/applications/blog/internal/common"
	"gitlab.arorms.cn/arorms/applications/blog/internal/repository"
)

type ICategoryService interface {
	List(ctx context.Context) ([]common.CategoryResponse, error)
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
