// internal/database/database.go
package database

import (
	"fmt"

	"github.com/LeonardoFirme/workflow/pkg/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// Credenciais configuradas para o seu ambiente local
	dsn := "root:748013@tcp(127.0.0.1:3306)/workflow_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Printf("Erro detalhado: %v\n", err)
		panic("Falha ao conectar no banco de dados")
	}

	fmt.Println("✅ Conexão com MySQL estabelecida.")

	// Auto-Migrate das tabelas profissionais: Workflows, Nodes e Auditoria (StatusLog)
	err = db.AutoMigrate(
		&models.Workflow{},
		&models.Node{},
		&models.StatusLog{},
	)

	if err != nil {
		fmt.Printf("Erro na migração: %v\n", err)
	} else {
		fmt.Println("✅ Migrações de tabelas concluídas com sucesso.")
	}

	DB = db
}