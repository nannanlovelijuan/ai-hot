package model

import (
	"time"

	"gorm.io/datatypes"
)

type Item struct {
	ID           string         `gorm:"type:varchar(36);primaryKey"                                          json:"id"`
	Title        string         `gorm:"type:text;not null"                                                   json:"title"`
	TitleEn      *string        `gorm:"type:text"                                                            json:"title_en,omitempty"`
	URL          string         `gorm:"type:varchar(2048);not null;uniqueIndex"                              json:"url"`
	SourceID     string         `gorm:"type:varchar(36);not null"                                            json:"source_id"`
	SourceName   *string        `gorm:"type:varchar(255)"                                                    json:"source_name,omitempty"`
	SourceHandle *string        `gorm:"type:varchar(100)"                                                    json:"source_handle,omitempty"`
	SourceAvatar *string        `gorm:"type:varchar(2048)"                                                   json:"source_avatar,omitempty"`
	PublishedAt  time.Time      `gorm:"not null"                                                             json:"published_at"`
	DiscoveredAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP"                                   json:"discovered_at"`
	RawContent   *string        `gorm:"type:longtext"                                                        json:"-"`
	Summary      *string        `gorm:"type:text"                                                            json:"summary,omitempty"`
	Category     *string        `gorm:"type:enum('ai-models','ai-products','industry','paper','tip')"        json:"category,omitempty"`
	Score        *uint8         `                                                                            json:"score"`
	IsSelected   bool           `gorm:"not null;default:false"                                               json:"is_selected"`
	Reason       *string        `gorm:"type:text"                                                            json:"reason,omitempty"`
	Tags         datatypes.JSON `gorm:"type:json"                                                            json:"tags"`
	MediaURLs    datatypes.JSON `gorm:"type:json"                                                            json:"media_urls"`
	Status       string         `gorm:"type:enum('PENDING','PROCESSING','DONE','FAILED');not null;default:'PENDING'" json:"status"`
	ProcessedAt  *time.Time     `                                                                            json:"processed_at,omitempty"`
	ErrorMsg     *string        `gorm:"type:text"                                                            json:"-"`
}
