package model

import (
	"time"

	"gorm.io/datatypes"
)

func (Daily) TableName() string { return "daily" }

type Daily struct {
	ID          string         `gorm:"type:varchar(36);primaryKey"          json:"id"`
	Date        string         `gorm:"type:varchar(10);not null;uniqueIndex" json:"date"`
	GeneratedAt time.Time      `gorm:"not null"                             json:"generated_at"`
	WindowStart time.Time      `gorm:"not null"                             json:"window_start"`
	WindowEnd   time.Time      `gorm:"not null"                             json:"window_end"`
	Content     datatypes.JSON `gorm:"type:json;not null"                   json:"content"`
}
