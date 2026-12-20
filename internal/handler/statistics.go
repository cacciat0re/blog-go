package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/cacciat0re/blog-go/internal/service"
)

type StatisticsHandler struct {
	svc service.ICloudflareStatisticsService
}

func NewStatisticsHandler(svc service.ICloudflareStatisticsService) *StatisticsHandler {
	return &StatisticsHandler{svc: svc}
}

func (h *StatisticsHandler) RegisterRoutes(r chi.Router) {
	r.Get("/api/statistics/country-traffic", h.CountryTraffic)
	r.Get("/api/statistics/date-traffic", h.DateTraffic)
}

// CountryTraffic returns summed visits per country for the trailing timeRange
// days. timeRange must be 1, 7, or 30.
func (h *StatisticsHandler) CountryTraffic(w http.ResponseWriter, r *http.Request) {
	var timeRange int
	switch r.URL.Query().Get("timeRange") {
	case "1":
		timeRange = 1
	case "7":
		timeRange = 7
	case "30":
		timeRange = 30
	default:
		http.Error(w, "timeRange must be 1, 7, or 30", http.StatusBadRequest)
		return
	}

	traffic, err := h.svc.CountryTraffic(r.Context(), timeRange)
	if err != nil {
		log.Printf("get country traffic: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(traffic); err != nil {
		log.Printf("encode country traffic: %v", err)
	}
}

// DateTraffic returns summed visits per day between from and to inclusive.
func (h *StatisticsHandler) DateTraffic(w http.ResponseWriter, r *http.Request) {
	from, err := time.Parse(time.DateOnly, r.URL.Query().Get("from"))
	if err != nil {
		http.Error(w, "from must be yyyy-mm-dd", http.StatusBadRequest)
		return
	}
	to, err := time.Parse(time.DateOnly, r.URL.Query().Get("to"))
	if err != nil {
		http.Error(w, "to must be yyyy-mm-dd", http.StatusBadRequest)
		return
	}
	if from.After(to) {
		http.Error(w, "from must not be after to", http.StatusBadRequest)
		return
	}

	traffic, err := h.svc.DateTraffic(r.Context(), from, to)
	if err != nil {
		log.Printf("get date traffic: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(traffic); err != nil {
		log.Printf("encode date traffic: %v", err)
	}
}
