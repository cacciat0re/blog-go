package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"gitlab.arorms.cn/arorms/applications/blog/internal/model"
)

type IPictureRepository interface {
	// FindGallery returns the pictures flagged for the public gallery, newest
	// first.
	FindGallery(ctx context.Context, limit, offset int) ([]model.Picture, int64, error)
	List(ctx context.Context, page, size int, sortBy, sortDir string) ([]model.Picture, int64, error)
	FindByID(ctx context.Context, id int64) (model.Picture, error)
	Create(ctx context.Context, picture *model.Picture) error
	Update(ctx context.Context, id int64, req *model.PictureUpdateReq) (model.Picture, error)
	Delete(ctx context.Context, id int64) error
}

type PictureRepository struct {
	db *gorm.DB
}

var _ IPictureRepository = (*PictureRepository)(nil)

func NewPictureRepository(db *gorm.DB) *PictureRepository {
	return &PictureRepository{db: db}
}

// galleryQuery builds the shared FROM/WHERE conditions of the public gallery.
// Count and Find each call it once: the same statement must not be reused
// because Count rewrites it.
func (r *PictureRepository) galleryQuery(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Model(&model.Picture{}).Where("show_in_gallery = ?", true)
}

func (r *PictureRepository) FindGallery(ctx context.Context, limit, offset int) ([]model.Picture, int64, error) {
	var total int64
	if err := r.galleryQuery(ctx).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var pictures []model.Picture
	if err := r.galleryQuery(ctx).
		Order("created_at DESC").
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&pictures).Error; err != nil {
		return nil, 0, err
	}
	return pictures, total, nil
}

// pictureSortColumns whitelists the admin list sort keys so ORDER BY is never
// built from raw input.
var pictureSortColumns = map[string]string{
	"createdAt": "created_at",
	"id":        "id",
}

func (r *PictureRepository) List(ctx context.Context, page, size int, sortBy, sortDir string) ([]model.Picture, int64, error) {
	query := func() *gorm.DB { return r.db.WithContext(ctx).Model(&model.Picture{}) }

	var total int64
	if err := query().Count(&total).Error; err != nil {
		return nil, 0, err
	}

	column, ok := pictureSortColumns[sortBy]
	if !ok {
		column = "created_at"
	}
	direction := "DESC"
	if sortDir == "asc" {
		direction = "ASC"
	}

	var pictures []model.Picture
	if err := query().
		Order(column + " " + direction).
		Order("id DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&pictures).Error; err != nil {
		return nil, 0, err
	}
	return pictures, total, nil
}

func (r *PictureRepository) FindByID(ctx context.Context, id int64) (model.Picture, error) {
	var picture model.Picture
	err := r.db.WithContext(ctx).First(&picture, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Picture{}, ErrNotFound
	}
	if err != nil {
		return model.Picture{}, err
	}
	return picture, nil
}

func (r *PictureRepository) Create(ctx context.Context, picture *model.Picture) error {
	return r.db.WithContext(ctx).Create(picture).Error
}

// Update patches only the fields present in the request; nil means untouched.
func (r *PictureRepository) Update(ctx context.Context, id int64, req *model.PictureUpdateReq) (model.Picture, error) {
	picture, err := r.FindByID(ctx, id)
	if err != nil {
		return model.Picture{}, err
	}

	if req.Alt != nil {
		picture.Alt = req.Alt
	}
	if req.ShowInGallery != nil {
		picture.ShowInGallery = *req.ShowInGallery
	}
	if err := r.db.WithContext(ctx).Save(&picture).Error; err != nil {
		return model.Picture{}, err
	}
	return picture, nil
}

func (r *PictureRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&model.Picture{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}