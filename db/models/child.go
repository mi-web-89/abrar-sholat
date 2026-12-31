package models

import (
	"time"

	"github.com/mi-web-89/abrar-sholat/pkg/domain"
	"gorm.io/gorm"
)

type Child struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	Name      string         `json:"name" gorm:"type:varchar(100);not null"`
	BirthDate domain.Date    `json:"birth_date" gorm:"type:date;not null"`
	Gender    domain.Gender  `json:"gender" gorm:"type:varchar(16);not null;check:chk_children_gender,gender IN ('laki_laki','perempuan')"`
	CreatedAt time.Time      `json:"created_at" gorm:"type:timestamptz;not null"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"type:timestamptz;not null"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	User User `json:"-" gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}
