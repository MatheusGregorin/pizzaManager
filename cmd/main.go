package main

import (
	"log"
	"pizzaria/handler"
	"pizzaria/internal/database"
	"pizzaria/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar o arquivo .env")
	}

	database.Connect()

	r := gin.Default()

	// Rota pública
	r.POST("/auth", handler.GenerateJWT)

	// Grupo de rotas protegidas
	v1 := r.Group("/api/v1")
	v1.Use(middleware.AuthMiddleware())
	{
		v1.GET("/pizzas", handler.GetPizzas)
		v1.POST("/pizza", handler.PostPizzas)
		v1.GET("/pizza/:id", handler.GetPizzasById)
		v1.DELETE("/pizza/:id", handler.DeletePizzaById)
		v1.PUT("/pizza/:id", handler.UpdatePizzaById)
		v1.POST("/pizzas/:id/review", handler.AddReviewToPizza)
	}

	r.Run(":8083")
}
