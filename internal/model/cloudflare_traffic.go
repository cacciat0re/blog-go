package model

// CloudflareTraffic is one country's Cloudflare traffic for a UTC day.
type CloudflareTraffic struct {
	ID          int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	Date        string `json:"date" gorm:"column:date;type:date;not null;uniqueIndex:uq_statistics_country_traffics_date_country_code,priority:1"`
	CountryCode string `json:"country_code" gorm:"column:country_code;size:10;not null;uniqueIndex:uq_statistics_country_traffics_date_country_code,priority:2"`
	Requests    int64  `json:"requests" gorm:"column:requests;not null"`
	Visits      int64  `json:"visits" gorm:"column:visits;not null"`
}

func (CloudflareTraffic) TableName() string {
	return "statistics_country_traffics"
}
