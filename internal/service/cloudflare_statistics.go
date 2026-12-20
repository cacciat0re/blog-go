package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cacciat0re/blog-go/internal/config"
	"github.com/cacciat0re/blog-go/internal/model"
	"github.com/cacciat0re/blog-go/internal/repository"
)

const cloudflareGraphQLEndpoint = "https://api.cloudflare.com/client/v4/graphql"

const cloudflareStatisticsQuery = `query GetStats($zoneTag: String!, $start: String!, $end: String!, $host: String!) {
  viewer {
    zones(filter: { zoneTag: $zoneTag }) {
      httpRequestsAdaptiveGroups(
        limit: 100,
        filter: {
          datetime_geq: $start,
          datetime_leq: $end,
          clientRequestHTTPHost: $host
        }
      ) {
        dimensions { clientCountryName }
        count
        sum { visits }
      }
    }
  }
}`

type ICloudflareStatisticsService interface {
	Sync(ctx context.Context, date time.Time) error
	CountryTraffic(ctx context.Context, timeRange int) (map[string]int64, error)
	DateTraffic(ctx context.Context, from, to time.Time) (map[string]int64, error)
}

type CloudflareStatisticsService struct {
	repository repository.ICloudflareTrafficRepository
	zoneID     string
	apiToken   string
	host       string
	client     *http.Client
}

func NewCloudflareStatisticsService(repo repository.ICloudflareTrafficRepository, cfg config.CloudflareConfig) ICloudflareStatisticsService {
	return &CloudflareStatisticsService{
		repository: repo,
		zoneID:     cfg.ZoneID,
		apiToken:   cfg.APIToken,
		host:       cfg.Host,
		client:     &http.Client{Timeout: 30 * time.Second},
	}
}

// Sync fetches one UTC day's traffic from Cloudflare and replaces the stored
// rows for that date.
func (s *CloudflareStatisticsService) Sync(ctx context.Context, date time.Time) error {
	if s.zoneID == "" || s.apiToken == "" {
		return fmt.Errorf("cloudflare zone_id and api_token are required")
	}

	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(time.Duration(attempt*10) * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("sync cloudflare statistics %s: %w", start.Format(time.DateOnly), ctx.Err())
			case <-timer.C:
			}
		}

		rows, err := s.fetch(ctx, start, end)
		if err != nil {
			lastErr = err
			continue
		}
		if len(rows) == 0 {
			return nil
		}
		if err := s.repository.ReplaceByDate(ctx, start, rows); err != nil {
			return fmt.Errorf("replace cloudflare traffic %s: %w", start.Format(time.DateOnly), err)
		}
		return nil
	}
	return fmt.Errorf("fetch cloudflare statistics %s: %w", start.Format(time.DateOnly), lastErr)
}

func (s *CloudflareStatisticsService) fetch(ctx context.Context, start, end time.Time) ([]model.CloudflareTraffic, error) {
	body, err := json.Marshal(map[string]any{
		"query": cloudflareStatisticsQuery,
		"variables": map[string]string{
			"zoneTag": s.zoneID,
			"start":   start.Format(time.RFC3339),
			"end":     end.Format(time.RFC3339),
			"host":    s.host,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("encode cloudflare request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cloudflareGraphQLEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create cloudflare request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call cloudflare graphql: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("cloudflare graphql status %d: %s", resp.StatusCode, payload)
	}

	var result struct {
		Data struct {
			Viewer struct {
				Zones []struct {
					HTTPRequestsAdaptiveGroups []struct {
						Dimensions struct {
							ClientCountryName string `json:"clientCountryName"`
						} `json:"dimensions"`
						Count int64 `json:"count"`
						Sum   struct {
							Visits int64 `json:"visits"`
						} `json:"sum"`
					} `json:"httpRequestsAdaptiveGroups"`
				} `json:"zones"`
			} `json:"viewer"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode cloudflare response: %w", err)
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("cloudflare graphql error: %s", result.Errors[0].Message)
	}
	if len(result.Data.Viewer.Zones) == 0 {
		return nil, nil
	}

	byCountry := make(map[string]*model.CloudflareTraffic)
	for _, group := range result.Data.Viewer.Zones[0].HTTPRequestsAdaptiveGroups {
		country := group.Dimensions.ClientCountryName
		if country == "" {
			country = "XX"
		}
		row, ok := byCountry[country]
		if !ok {
			row = &model.CloudflareTraffic{CountryCode: country}
			byCountry[country] = row
		}
		row.Requests += group.Count
		row.Visits += group.Sum.Visits
	}

	rows := make([]model.CloudflareTraffic, 0, len(byCountry))
	for _, row := range byCountry {
		rows = append(rows, *row)
	}
	return rows, nil
}

func (s *CloudflareStatisticsService) CountryTraffic(ctx context.Context, timeRange int) (map[string]int64, error) {
	now := time.Now().UTC()
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -timeRange)
	traffic, err := s.repository.SumVisitsByCountry(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("sum cloudflare country traffic: %w", err)
	}
	return traffic, nil
}

func (s *CloudflareStatisticsService) DateTraffic(ctx context.Context, from, to time.Time) (map[string]int64, error) {
	traffic, err := s.repository.SumVisitsByDate(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("sum cloudflare date traffic: %w", err)
	}
	return traffic, nil
}
