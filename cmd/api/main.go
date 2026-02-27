// cmd/api/main.go
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/LeonardoFirme/workflow/internal/database"
	"github.com/LeonardoFirme/workflow/internal/handler"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Carrega .env se existir
	_ = godotenv.Load()

	database.ConnectDB()

	app := fiber.New(fiber.Config{
		AppName: "LeonardoFirme Workflow Engine v1",
	})

	// Rotas
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"status": "online"})
	})

	api := app.Group("/api/v1")
	api.Post("/workflows", handler.CreateWorkflow)
	api.Get("/workflows", handler.GetWorkflows)
	api.Patch("/nodes/:id/status", handler.UpdateNodeStatus)

	// Canal para capturar sinais do sistema (SIGINT, SIGTERM)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Println("🚀 Servidor rodando na porta :3000")
		if err := app.Listen(":3000"); err != nil {
			log.Panic(err)
		}
	}()

	<-sigChan // Bloqueia aqui até receber um sinal
	fmt.Println("Shutting down server...")
	_ = app.Shutdown()
	fmt.Println("Server gracefully stopped.")
}