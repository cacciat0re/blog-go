package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/cacciat0re/blog-go/internal/service"
)

// RunCloudflareStatistics triggers the Cloudflare sync every day at 00:30 UTC
// for the previous UTC day.
func RunCloudflareStatistics(svc service.ICloudflareStatisticsService) {
	for {
		now := time.Now().UTC()
		slot := time.Date(now.Year(), now.Month(), now.Day(), 0, 30, 0, 0, time.UTC)
		if !slot.After(now) {
			slot = slot.AddDate(0, 0, 1)
		}

		timer := time.NewTimer(time.Until(slot))
		<-timer.C

		date := slot.AddDate(0, 0, -1)
		if err := svc.Sync(context.Background(), date); err != nil {
			log.Printf("sync cloudflare statistics %s: %v", date.Format(time.DateOnly), err)
		}
	}
}
