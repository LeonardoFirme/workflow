// pkg/models/status_log.go
package models

import "time"

type StatusLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	NodeID     string    `gorm:"type:varchar(191);index" json:"node_id"`
	FromStatus Status    `gorm:"type:varchar(50)" json:"from_status"`
	ToStatus   Status    `gorm:"type:varchar(50)" json:"to_status"`
	CreatedAt  time.Time `json:"created_at"`
}