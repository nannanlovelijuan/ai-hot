package model

import (
	"time"

	"gorm.io/datatypes"
)

func (Daily) TableName() string { return "daily" }

type Daily struct {
	ID          string         `gorm:"type:varchar(36);primaryKey"`
	Date        string         `gorm:"type:varchar(10);not null;uniqueIndex"`
	GeneratedAt time.Time      `gorm:"not null"`
	WindowStart time.Time      `gorm:"not null"`
	WindowEnd   time.Time      `gorm:"not null"`
	Content     datatypes.JSON `gorm:"type:json;not null"`
}
