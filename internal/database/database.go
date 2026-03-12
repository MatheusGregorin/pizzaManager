package database

import (
	"fmt"
	"log"
	"os"
	"pizzaria/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {

	// String de conexão (DSN)
	dsn := os.Getenv("DATABASE_URL")

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Printf("Falha na conexão: %v\n", err)
		return
	}

	fmt.Println("Conexão estabelecida com sucesso!")

	DB = database

	err = DB.AutoMigrate(&models.Pizza{}, &models.Review{})
	if err != nil {
		log.Fatal("Falha ao rodar a migração: ", err)
	}

	fmt.Println("Banco de dados sincronizado!")
}
