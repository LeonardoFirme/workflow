// internal/handler/workflow_handler.go
package handler

import (
	"time"

	"github.com/LeonardoFirme/workflow/internal/database"
	"github.com/LeonardoFirme/workflow/pkg/models"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CreateWorkflow persiste um novo fluxo e seus nós
func CreateWorkflow(c *fiber.Ctx) error {
	wf := new(models.Workflow)
	if err := c.BodyParser(wf); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Payload inválido"})
	}

	wf.ID = uuid.New().String()
	wf.CreatedAt = time.Now()
	wf.UpdatedAt = time.Now()

	// Associa o ID do workflow aos nodes antes de salvar
	for i := range wf.Nodes {
		wf.Nodes[i].WorkflowID = wf.ID
	}

	if err := database.DB.Create(&wf).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Erro ao salvar no banco"})
	}

	return c.Status(201).JSON(wf)
}

// GetWorkflows retorna todos os fluxos com seus respectivos nós
func GetWorkflows(c *fiber.Ctx) error {
	var workflows []models.Workflow
	database.DB.Preload("Nodes").Find(&workflows)
	return c.JSON(workflows)
}