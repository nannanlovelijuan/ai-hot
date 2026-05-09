package model

import (
	"time"
	"gorm.io/datatypes"
)

type Source struct {
	ID             string         `gorm:"type:varchar(36);primaryKey"`
	Type           string         `gorm:"type:enum('RSS','WEB','X_ACCOUNT');not null"`
	Name           string         `gorm:"type:varchar(255);not null"`
	Config         datatypes.JSON `gorm:"type:json;not null"`
	Enabled        bool           `gorm:"not null;default:true"`
	FetchInterval  int            `gorm:"not null;default:15"`
	LastFetchedAt  *time.Time     ``
	LastError      *string        `gorm:"type:text"`
}
