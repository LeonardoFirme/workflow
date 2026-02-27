// internal/handler/transition_handler.go
package handler

import (
	"time"

	"github.com/LeonardoFirme/workflow/internal/database"
	"github.com/LeonardoFirme/workflow/internal/engine"
	"github.com/LeonardoFirme/workflow/internal/service"
	"github.com/LeonardoFirme/workflow/pkg/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func UpdateNodeStatus(c *fiber.Ctx) error {
	nodeID := c.Params("id")
	var req struct {
		NewStatus models.Status `json:"new_status"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Payload inválido"})
	}

	// Variáveis para armazenar dados para o Webhook pós-transação
	var node models.Node
	var oldStatus models.Status

	// Iniciamos uma transação para garantir integridade (Padrão ERP)
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&node, "id = ?", nodeID).Error; err != nil {
			return err
		}

		// Validação pela Engine
		sm := engine.NewStateMachine()
		if err := sm.Validate(node.Status, req.NewStatus); err != nil {
			return err
		}

		oldStatus = node.Status
		node.Status = req.NewStatus

		// 1. Atualiza o Node
		if err := tx.Save(&node).Error; err != nil {
			return err
		}

		// 2. Cria o Log de Auditoria
		logEntry := models.StatusLog{
			NodeID:     node.ID,
			FromStatus: oldStatus,
			ToStatus:   req.NewStatus,
		}

		return tx.Create(&logEntry).Error
	})

	if err != nil {
		return c.Status(422).JSON(fiber.Map{"error": err.Error()})
	}

	// --- DISPARO DO WEBHOOK (Pós-Sucesso) ---
	// Simulação de busca de URL (Em um ERP real, você buscaria do banco de WebhookConfigs)
	webhookUrl := "http://seu-backend-laravel.test/api/workflow-webhook"

	service.DispatchWebhook(webhookUrl, service.WebhookPayload{
		NodeID:    node.ID,
		OldStatus: string(oldStatus),
		NewStatus: string(node.Status),
		Timestamp: time.Now(),
	})

	return c.JSON(fiber.Map{
		"message": "Transição concluída, auditada e notificada",
		"status":  node.Status,
	})
}