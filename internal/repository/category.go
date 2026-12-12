package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"gitlab.arorms.cn/cacc/blog-go/internal/common"
	"gitlab.arorms.cn/cacc/blog-go/internal/model"
)

type ICategoryRepository interface {
	FindAll(ctx context.Context) ([]common.CategoryResponse, error)
	FindByID(ctx context.Context, id int64) (model.Category, error)
	Create(ctx context.Context, req *model.CategoryUpsertReq) (model.Category, error)
	Update(ctx context.Context, id int64, req *model.CategoryUpsertReq) (model.Category, error)
	Delete(ctx context.Context, id int64) error
}

type CategoryRepository struct {
	db *gorm.DB
}

var _ ICategoryRepository = (*CategoryRepository)(nil)

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) FindAll(ctx context.Context) ([]common.CategoryResponse, error) {
	items := make([]common.CategoryResponse, 0)
	err := r.db.WithContext(ctx).
		Table("categories AS c").
		Select("c.id, c.slug, c.name, c.parent_id").
		Order("c.id ASC").
		Scan(&items).Error
	return items, err
}

func (r *CategoryRepository) FindByID(ctx context.Context, id int64) (model.Category, error) {
	var category model.Category
	err := r.db.WithContext(ctx).First(&category, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Category{}, ErrNotFound
	}
	if err != nil {
		return model.Category{}, err
	}
	return category, nil
}

func (r *CategoryRepository) Create(ctx context.Context, req *model.CategoryUpsertReq) (model.Category, error) {
	category := model.Category{
		Slug:     req.Slug,
		Name:     req.Name,
		ParentID: req.ParentID,
	}
	if err := r.db.WithContext(ctx).Omit("Parent").Create(&category).Error; err != nil {
		return model.Category{}, err
	}
	return category, nil
}

func (r *CategoryRepository) Update(ctx context.Context, id int64, req *model.CategoryUpsertReq) (model.Category, error) {
	var category model.Category
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Category{}, ErrNotFound
	}
	if err != nil {
		return model.Category{}, err
	}

	category.Slug = req.Slug
	category.Name = req.Name
	category.ParentID = req.ParentID
	if err := r.db.WithContext(ctx).Omit("Parent").Save(&category).Error; err != nil {
		return model.Category{}, err
	}
	return category, nil
}

// Delete promotes the children of the category to top-level and removes the
// row. Articles are detached by the articles.category_id ON DELETE SET NULL
// foreign key.
func (r *CategoryRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Category{}).Where("parent_id = ?", id).Update("parent_id", nil).Error; err != nil {
			return err
		}
		result := tx.Delete(&model.Category{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		return nil
	})
}
