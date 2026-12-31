package models

import (
	"time"

	"github.com/mi-web-89/abrar-sholat/pkg/domain"
)

type ChildBadge struct {
	ID        uint             `json:"id" gorm:"primaryKey"`
	ChildID   uint             `json:"child_id" gorm:"not null;index;uniqueIndex:uq_child_badges_child_code,priority:1"`
	Code      domain.BadgeCode `json:"code" gorm:"type:varchar(16);not null;uniqueIndex:uq_child_badges_child_code,priority:2;check:chk_child_badges_code,code IN ('rajin','konsisten','istikamah')"`
	AwardedAt time.Time        `json:"awarded_at" gorm:"type:timestamptz;not null"`

	Child Child `json:"-" gorm:"foreignKey:ChildID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}
