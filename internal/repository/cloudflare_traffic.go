package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/cacciat0re/blog-go/internal/model"
)

type ICloudflareTrafficRepository interface {
	ReplaceByDate(ctx context.Context, date time.Time, rows []model.CloudflareTraffic) error
	SumVisitsByCountry(ctx context.Context, since time.Time) (map[string]int64, error)
	SumVisitsByDate(ctx context.Context, from, to time.Time) (map[string]int64, error)
}

type CloudflareTrafficRepository struct {
	db *gorm.DB
}

var _ ICloudflareTrafficRepository = (*CloudflareTrafficRepository)(nil)

func NewCloudflareTrafficRepository(db *gorm.DB) *CloudflareTrafficRepository {
	return &CloudflareTrafficRepository{db: db}
}

// ReplaceByDate replaces every row for the given UTC day. An empty slice is
// a no-op so a failed or empty fetch never wipes existing rows.
func (r *CloudflareTrafficRepository) ReplaceByDate(ctx context.Context, date time.Time, rows []model.CloudflareTraffic) error {
	if len(rows) == 0 {
		return nil
	}
	dateStr := date.UTC().Format(time.DateOnly)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("date = ?", dateStr).Delete(&model.CloudflareTraffic{}).Error; err != nil {
			return err
		}
		for i := range rows {
			rows[i].ID = 0
			rows[i].Date = dateStr
		}
		return tx.Create(&rows).Error
	})
}

func (r *CloudflareTrafficRepository) SumVisitsByCountry(ctx context.Context, since time.Time) (map[string]int64, error) {
	var rows []struct {
		CountryCode string
		Visits      int64
	}
	err := r.db.WithContext(ctx).
		Table("statistics_country_traffics").
		Select("country_code, SUM(visits)::bigint AS visits").
		Where("date >= ?", since.UTC().Format(time.DateOnly)).
		Group("country_code").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	traffic := make(map[string]int64, len(rows))
	for _, row := range rows {
		traffic[row.CountryCode] = row.Visits
	}
	return traffic, nil
}

func (r *CloudflareTrafficRepository) SumVisitsByDate(ctx context.Context, from, to time.Time) (map[string]int64, error) {
	var rows []struct {
		Date   string
		Visits int64
	}
	err := r.db.WithContext(ctx).
		Table("statistics_country_traffics").
		Select("date::text AS date, SUM(visits)::bigint AS visits").
		Where("date BETWEEN ? AND ?", from.UTC().Format(time.DateOnly), to.UTC().Format(time.DateOnly)).
		Group("date").
		Order("date").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	traffic := make(map[string]int64, len(rows))
	for _, row := range rows {
		traffic[row.Date] = row.Visits
	}
	return traffic, nil
}
