package model

import (
	"time"
	"gorm.io/datatypes"
)

type Item struct {
	ID            string         `gorm:"type:varchar(36);primaryKey"`
	Title         string         `gorm:"type:text;not null"`
	TitleEn       *string        `gorm:"type:text"`
	URL           string         `gorm:"type:varchar(2048);not null;uniqueIndex"`
	SourceID      string         `gorm:"type:varchar(36);not null"`
	SourceName    *string        `gorm:"type:varchar(255)"`
	SourceHandle  *string        `gorm:"type:varchar(100)"`
	SourceAvatar  *string        `gorm:"type:varchar(2048)"`
	PublishedAt   time.Time      `gorm:"not null"`
	DiscoveredAt  time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP"`
	RawContent    *string        `gorm:"type:longtext"`
	Summary       *string        `gorm:"type:text"`
	Category      *string        `gorm:"type:enum('ai-models','ai-products','industry','paper','tip')"`
	Score         *uint8         ``
	IsSelected    bool           `gorm:"not null;default:false"`
	Reason        *string        `gorm:"type:text"`
	Tags          datatypes.JSON `gorm:"type:json"`
	MediaURLs     datatypes.JSON `gorm:"type:json"`
	Status        string         `gorm:"type:enum('PENDING','PROCESSING','DONE','FAILED');not null;default:'PENDING'"`
	ProcessedAt   *time.Time     ``
	ErrorMsg      *string        `gorm:"type:text"`
}
