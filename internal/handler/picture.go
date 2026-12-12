package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"gitlab.arorms.cn/cacc/blog-go/internal/model"
	"gitlab.arorms.cn/cacc/blog-go/internal/service"
)

// PictureHandler is the admin JSON API for pictures: upload, metadata update and
// delete. The public gallery is served as HTML by the view handlers.

const maxUploadBodySize = 16<<20 + 1<<20 // picture limit plus form overhead

type PictureHandler struct {
	pictures service.IPictureService
}

func NewPictureHandler(pictures service.IPictureService) *PictureHandler {
	return &PictureHandler{pictures: pictures}
}

func (h *PictureHandler) RegisterRoutes(r chi.Router) {
	r.Get("/api/pictures", h.List)
	r.Get("/api/pictures/{id}", h.GetByID)
	r.Post("/api/pictures/upload", h.Upload)
	r.Put("/api/pictures/{id}", h.Update)
	r.Delete("/api/pictures/{id}", h.Delete)
}

// List is the admin picture list: page/size/sortBy/sortDir query parameters.
func (h *PictureHandler) List(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()

	page, err := strconv.Atoi(values.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	size, err := strconv.Atoi(values.Get("size"))
	if err != nil || size <= 0 {
		size = 20
	}
	sortBy := values.Get("sortBy")
	if sortBy == "" {
		sortBy = "createdAt"
	}
	sortDir := values.Get("sortDir")
	if sortDir == "" {
		sortDir = "desc"
	}

	pictures, total, err := h.pictures.List(r.Context(), page, size, sortBy, sortDir)
	if err != nil {
		log.Printf("list pictures: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"content": pictures,
		"total":   total,
		"page":    page,
		"size":    size,
	}); err != nil {
		log.Printf("encode admin picture list: %v", err)
	}
}

// GetByID returns one picture.
func (h *PictureHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid picture id", http.StatusBadRequest)
		return
	}

	picture, err := h.pictures.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrPictureNotFound) {
			http.Error(w, "picture not found", http.StatusNotFound)
			return
		}
		log.Printf("get picture %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(picture); err != nil {
		log.Printf("encode picture %d: %v", id, err)
	}
}

// Upload stores a multipart upload: file (required), alt and showInGallery
// (optional form fields).
func (h *PictureHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBodySize)
	if err := r.ParseMultipartForm(maxUploadBodySize); err != nil {
		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	alt := r.PostFormValue("alt")
	showInGallery := false
	if v := r.PostFormValue("showInGallery"); v != "" {
		show, err := strconv.ParseBool(v)
		if err != nil {
			http.Error(w, "invalid showInGallery", http.StatusBadRequest)
			return
		}
		showInGallery = show
	}

	picture, err := h.pictures.Upload(r.Context(), file, header.Filename, header.Header.Get("Content-Type"), header.Size, alt, showInGallery)
	if err != nil {
		log.Printf("upload picture: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(picture); err != nil {
		log.Printf("encode uploaded picture %d: %v", picture.ID, err)
	}
}

// Update patches the picture metadata from a JSON body; absent fields are
// left untouched.
func (h *PictureHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid picture id", http.StatusBadRequest)
		return
	}

	var req model.PictureUpdateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	picture, err := h.pictures.Update(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, service.ErrPictureNotFound) {
			http.Error(w, "picture not found", http.StatusNotFound)
			return
		}
		log.Printf("update picture %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(picture); err != nil {
		log.Printf("encode updated picture %d: %v", id, err)
	}
}

// Delete removes the picture with the given id together with its stored
// objects.
func (h *PictureHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid picture id", http.StatusBadRequest)
		return
	}

	if err := h.pictures.Delete(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrPictureNotFound) {
			http.Error(w, "picture not found", http.StatusNotFound)
			return
		}
		log.Printf("delete picture %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}