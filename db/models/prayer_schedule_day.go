package models

import (
	"time"

	"github.com/mi-web-89/abrar-sholat/pkg/domain"
)

type PrayerScheduleDay struct {
	ID        uint            `json:"id" gorm:"primaryKey"`
	Province  string          `json:"province" gorm:"type:varchar(100);not null;uniqueIndex:uq_prayer_schedule_days_location_date,priority:1"`
	City      string          `json:"city" gorm:"type:varchar(100);not null;uniqueIndex:uq_prayer_schedule_days_location_date,priority:2"`
	Date      domain.Date     `json:"date" gorm:"type:date;not null;uniqueIndex:uq_prayer_schedule_days_location_date,priority:3"`
	Subuh     domain.WallTime `json:"subuh" gorm:"type:time;not null"`
	Dzuhur    domain.WallTime `json:"dzuhur" gorm:"type:time;not null"`
	Ashar     domain.WallTime `json:"ashar" gorm:"type:time;not null"`
	Maghrib   domain.WallTime `json:"maghrib" gorm:"type:time;not null"`
	Isya      domain.WallTime `json:"isya" gorm:"type:time;not null"`
	FetchedAt time.Time       `json:"fetched_at" gorm:"type:timestamptz;not null"`
}
