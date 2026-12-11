package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	_ "golang.org/x/image/webp"

	"gitlab.arorms.cn/cacc/blog-go/internal/auth"
	"gitlab.arorms.cn/cacc/blog-go/internal/config"
	"gitlab.arorms.cn/cacc/blog-go/internal/model"
	"gitlab.arorms.cn/cacc/blog-go/internal/repository"
	"gitlab.arorms.cn/cacc/blog-go/internal/storage"
)

const (
	maxPictureSize = 16 << 20 // 16 MB, same limit as the legacy backend
	thumbnailSize  = 512     // thumbnails fit inside a 512x512 box

	originalsPrefix  = "originals"
	thumbnailsPrefix = "thumbnails"
)

// pictureExtensions maps the allowed content types to the object key
// extension: the extension always comes from the content type, never from the
// user-supplied filename.
var pictureExtensions = map[string]string{
	"image/jpeg":    "jpg",
	"image/png":     "png",
	"image/gif":     "gif",
	"image/webp":    "webp",
	"image/svg+xml": "svg",
}

var ErrPictureNotFound = errors.New("picture not found")

type IPictureService interface {
	// GetGallery returns one page of gallery pictures plus the total count.
	GetGallery(ctx context.Context, limit, offset int) (model.PageResponse[model.Picture], error)
	List(ctx context.Context, page, size int, sortBy, sortDir string) ([]model.Picture, int64, error)
	GetByID(ctx context.Context, id int64) (model.Picture, error)
	Upload(ctx context.Context, file io.ReadSeeker, originalFilename, contentType string, size int64, alt string, showInGallery bool) (model.Picture, error)
	Update(ctx context.Context, id int64, req *model.PictureUpdateReq) (model.Picture, error)
	Delete(ctx context.Context, id int64) error
}

type PictureService struct {
	repository repository.IPictureRepository
	store      storage.ObjectStorage
	endpoint   string
	bucket     string
}

func NewPictureService(repo repository.IPictureRepository, store storage.ObjectStorage, cfg config.MinIOConfig) IPictureService {
	return &PictureService{
		repository: repo,
		store:      store,
		endpoint:   cfg.Endpoint,
		bucket:     cfg.Bucket,
	}
}

func (s *PictureService) GetGallery(ctx context.Context, limit, offset int) (model.PageResponse[model.Picture], error) {
	items, total, err := s.repository.FindGallery(ctx, limit, offset)
	if err != nil {
		return model.PageResponse[model.Picture]{}, fmt.Errorf("list gallery pictures: %w", err)
	}

	totalPages := 0
	if limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return model.PageResponse[model.Picture]{
		Content:    items,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		TotalPages: totalPages,
		HasNext:    int64(offset+len(items)) < total,
	}, nil
}

func (s *PictureService) List(ctx context.Context, page, size int, sortBy, sortDir string) ([]model.Picture, int64, error) {
	items, total, err := s.repository.List(ctx, page, size, sortBy, sortDir)
	if err != nil {
		return nil, 0, fmt.Errorf("list pictures: %w", err)
	}
	return items, total, nil
}

func (s *PictureService) GetByID(ctx context.Context, id int64) (model.Picture, error) {
	picture, err := s.repository.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Picture{}, ErrPictureNotFound
	}
	if err != nil {
		return model.Picture{}, fmt.Errorf("get picture %d: %w", id, err)
	}
	return picture, nil
}

// Upload validates the file, stores the original plus a thumbnail (skipped
// for SVG) under the uuid object name, and records the metadata row.
func (s *PictureService) Upload(ctx context.Context, file io.ReadSeeker, originalFilename, contentType string, size int64, alt string, showInGallery bool) (model.Picture, error) {
	if size == 0 {
		return model.Picture{}, errors.New("file is empty")
	}
	if size > maxPictureSize {
		return model.Picture{}, errors.New("file size exceeds limit of 16MB")
	}
	ext, ok := pictureExtensions[contentType]
	if !ok {
		return model.Picture{}, fmt.Errorf("file type %q is not allowed", contentType)
	}

	filename := uuid.New().String() + "." + ext
	originalKey := originalsPrefix + "/" + filename
	if err := s.store.Put(ctx, originalKey, file, size, contentType); err != nil {
		return model.Picture{}, fmt.Errorf("put picture object %s: %w", originalKey, err)
	}

	var thumbnailURL *string
	if contentType != "image/svg+xml" {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return model.Picture{}, fmt.Errorf("rewind picture %s: %w", originalKey, err)
		}
		img, err := imaging.Decode(file)
		if err != nil {
			return model.Picture{}, fmt.Errorf("decode picture %s: %w", originalKey, err)
		}
		thumb := imaging.Fit(img, thumbnailSize, thumbnailSize, imaging.Linear)

		format, thumbType := imaging.PNG, "image/png"
		if contentType == "image/jpeg" {
			format, thumbType = imaging.JPEG, "image/jpeg"
		}
		var buf bytes.Buffer
		if err := imaging.Encode(&buf, thumb, format); err != nil {
			return model.Picture{}, fmt.Errorf("encode thumbnail %s: %w", originalKey, err)
		}
		thumbnailKey := thumbnailsPrefix + "/" + filename
		if err := s.store.Put(ctx, thumbnailKey, &buf, int64(buf.Len()), thumbType); err != nil {
			return model.Picture{}, fmt.Errorf("put thumbnail object %s: %w", thumbnailKey, err)
		}
		url := s.endpoint + "/" + s.bucket + "/" + thumbnailKey
		thumbnailURL = &url
	}

	principal, _ := auth.PrincipalFromContext(ctx)

	picture := model.Picture{
		Filename:         filename,
		OriginalFilename: originalFilename,
		MimeType:         contentType,
		Size:             size,
		URL:              s.endpoint + "/" + s.bucket + "/" + originalKey,
		ThumbnailURL:     thumbnailURL,
		Alt:              nil,
		UploaderID:       principal.Subject,
		ShowInGallery:    showInGallery,
	}
	if alt != "" {
		picture.Alt = &alt
	}
	if err := s.repository.Create(ctx, &picture); err != nil {
		// The row is the source of truth: without it the stored objects are
		// invisible orphans, so clean them up best-effort.
		deleteCtx := context.WithoutCancel(ctx)
		_ = s.store.Delete(deleteCtx, originalKey)
		if thumbnailURL != nil {
			_ = s.store.Delete(deleteCtx, thumbnailsPrefix+"/"+filename)
		}
		return model.Picture{}, fmt.Errorf("create picture record: %w", err)
	}
	return picture, nil
}

func (s *PictureService) Update(ctx context.Context, id int64, req *model.PictureUpdateReq) (model.Picture, error) {
	picture, err := s.repository.Update(ctx, id, req)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Picture{}, ErrPictureNotFound
	}
	if err != nil {
		return model.Picture{}, fmt.Errorf("update picture %d: %w", id, err)
	}
	return picture, nil
}

// Delete removes the database row first — a leftover object is an invisible
// orphan, but a row pointing at a missing object would break the gallery —
// then the stored objects best-effort on a context that survives client
// disconnects.
func (s *PictureService) Delete(ctx context.Context, id int64) error {
	picture, err := s.repository.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrPictureNotFound
	}
	if err != nil {
		return fmt.Errorf("get picture %d: %w", id, err)
	}

	if err := s.repository.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrPictureNotFound
		}
		return fmt.Errorf("delete picture %d: %w", id, err)
	}

	deleteCtx := context.WithoutCancel(ctx)
	if err := s.store.Delete(deleteCtx, originalsPrefix+"/"+picture.Filename); err != nil {
		log.Printf("delete picture object %s: %v", picture.Filename, err)
	}
	if picture.ThumbnailURL != nil {
		if err := s.store.Delete(deleteCtx, thumbnailsPrefix+"/"+picture.Filename); err != nil {
			log.Printf("delete picture thumbnail %s: %v", picture.Filename, err)
		}
	}
	return nil
}