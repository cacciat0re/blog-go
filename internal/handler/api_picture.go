package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"gitlab.arorms.cn/arorms/applications/blog/internal/common"
	"gitlab.arorms.cn/arorms/applications/blog/internal/service"
)

type PictureAPI struct {
	pictures service.IPictureService
}

func NewPictureAPI(pictures service.IPictureService) *PictureAPI {
	return &PictureAPI{pictures: pictures}
}

func (h *PictureAPI) RegisterRoutes(r chi.Router) {
	r.Get("/api/gallery", h.GetGallery)
}

// GetGallery 分页列出画廊图片，limit/offset 查询参数。
func (h *PictureAPI) GetGallery(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()

	limit, err := strconv.Atoi(values.Get("limit"))
	if err != nil || limit <= 0 {
		limit = common.DefaultArticleListLimit
	}
	offset, err := strconv.Atoi(values.Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	result, err := h.pictures.GetGallery(r.Context(), limit, offset)
	if err != nil {
		log.Printf("list gallery: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("encode gallery: %v", err)
	}
}
