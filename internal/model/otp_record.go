package model

import "time"

type OTPRecord struct {
	ID         uint      `gorm:"primaryKey"`
	Target     string    `gorm:"index;size:255;not null"`
	Code       string    `gorm:"size:16;not null"`
	Source     string    `gorm:"size:32;not null"`
	Subject    string    `gorm:"size:512"`
	ReceivedAt time.Time `gorm:"index;not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
