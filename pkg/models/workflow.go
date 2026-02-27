// pkg/models/workflow.go
package models

import (
	"time"
	"gorm.io/datatypes"
)

type Status string

const (
	StatusDraft     Status = "DRAFT"
	StatusPending   Status = "PENDING"
	StatusActive    Status = "ACTIVE"
	StatusCompleted Status = "COMPLETED"
	StatusArchived  Status = "ARCHIVED"
)

// Workflow representa a estrutura principal do fluxograma
type Workflow struct {
	ID        string         `gorm:"primaryKey;type:varchar(191)" json:"id"`
	Title     string         `gorm:"type:varchar(255);not null" json:"title"`
	Version   int            `gorm:"default:1" json:"version"`
	// Definimos Nodes como uma relação real para manter a integridade referencial
	Nodes     []Node         `gorm:"foreignKey:WorkflowID" json:"nodes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// Node representa um ponto de decisão ou ação
type Node struct {
	ID         string         `gorm:"primaryKey;type:varchar(191)" json:"id"`
	WorkflowID string         `gorm:"type:varchar(191);index" json:"workflow_id"`
	Type       string         `gorm:"type:varchar(50)" json:"type"`
	Label      string         `gorm:"type:varchar(255)" json:"label"`
	Status     Status         `gorm:"type:varchar(50)" json:"status"`
	// Metadata agora é tratado como JSON nativo no banco
	Metadata   datatypes.JSON `json:"metadata"`
}