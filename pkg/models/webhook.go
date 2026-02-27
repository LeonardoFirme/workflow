// pkg/models/webhook.go
package models

import "time"

type WebhookConfig struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Url       string    `gorm:"type:varchar(255);not null" json:"url"`
	Event     string    `gorm:"type:varchar(50);index" json:"event"`
	Secret    string    `gorm:"type:varchar(100)" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}