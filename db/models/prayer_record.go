package models

import (
	"time"

	"github.com/mi-web-89/abrar-sholat/pkg/domain"
)

type PrayerRecord struct {
	ID         uint               `json:"id" gorm:"primaryKey"`
	ChildID    uint               `json:"child_id" gorm:"not null;index;uniqueIndex:uq_prayer_records_child_date_prayer,priority:1;index:idx_prayer_records_child_date,priority:1"`
	Date       domain.Date        `json:"date" gorm:"type:date;not null;uniqueIndex:uq_prayer_records_child_date_prayer,priority:2;index:idx_prayer_records_child_date,priority:2"`
	Prayer     domain.Prayer      `json:"prayer" gorm:"type:varchar(16);not null;uniqueIndex:uq_prayer_records_child_date_prayer,priority:3;check:chk_prayer_records_prayer,prayer IN ('subuh','dzuhur','ashar','maghrib','isya')"`
	Status     domain.Status      `json:"status" gorm:"type:varchar(16);not null;check:chk_prayer_records_status,status IN ('tepat_waktu','terlambat','tidak_sholat')"`
	Reason     *domain.Reason     `json:"reason" gorm:"type:varchar(16);check:chk_prayer_records_reason,reason IS NULL OR reason IN ('sakit','safar')"`
	QadaStatus *domain.QadaStatus `json:"qada_status" gorm:"type:varchar(16);check:chk_prayer_records_qada_status,qada_status IS NULL OR qada_status IN ('belum','sudah')"`
	QadaDate   *domain.Date       `json:"qada_date" gorm:"type:date;check:chk_prayer_records_state,(status = 'tidak_sholat' AND reason IS NOT NULL AND qada_status IS NOT NULL AND ((qada_status = 'belum' AND qada_date IS NULL) OR (qada_status = 'sudah' AND qada_date IS NOT NULL AND qada_date >= \"date\"))) OR (status <> 'tidak_sholat' AND reason IS NULL AND qada_status IS NULL AND qada_date IS NULL)"`
	CreatedAt  time.Time          `json:"created_at" gorm:"type:timestamptz;not null"`
	UpdatedAt  time.Time          `json:"updated_at" gorm:"type:timestamptz;not null"`

	Child Child `json:"-" gorm:"foreignKey:ChildID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}
