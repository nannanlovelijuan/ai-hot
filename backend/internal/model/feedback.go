package model

import "time"

// Feedback 存储用户提交的反馈内容。
type Feedback struct {
	ID        string    `gorm:"type:varchar(36);primaryKey"`
	Content   string    `gorm:"type:text;not null"`
	Contact   *string   `gorm:"type:varchar(200)"`
	CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	IP        *string   `gorm:"type:varchar(45)"`
}
