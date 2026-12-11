package model

import (
	"time"
	"uuid"
)

// Picture describes an image stored in MinIO; the database keeps only
// metadata and the public URLs, exactly as the legacy backend did.
type Picture struct {
	ID               int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Filename         string    `json:"filename" gorm:"column:filename;size:255;not null"`
	OriginalFilename string    `json:"original_filename" gorm:"column:original_filename;size:255;not null"`
	MimeType         string    `json:"mime_type" gorm:"column:mime_type;size:100;not null"`
	Size             int64     `json:"size" gorm:"column:size;not null"`
	URL              string    `json:"url" gorm:"column:url;size:500;not null"`
	ThumbnailURL     *string   `json:"thumbnail_url" gorm:"column:thumbnail_url;size:500"`
	Alt              *string   `json:"alt" gorm:"column:alt;size:500"`
	UploaderID       uuid.UUID `json:"uploader_id" gorm:"column:uploader_id;"`
	ShowInGallery    bool      `json:"show_in_gallery" gorm:"column:show_in_gallery;not null;default:false"`
	CreatedAt        time.Time `json:"created_at" gorm:"column:created_at;not null"`
}

// PictureUpdateReq is the metadata-only update: a nil field is left untouched.
type PictureUpdateReq struct {
	Alt           *string `json:"alt"`
	ShowInGallery *bool   `json:"show_in_gallery"`
}
