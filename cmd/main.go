package main

import (
	"pizzaria/handler"
	"pizzaria/internal/data"

	"github.com/gin-gonic/gin"
)

func main() {

	data.LoadPizzas()

	r := gin.Default()

	r.GET("/pizzas", handler.GetPizzas)
	r.POST("/pizza", handler.PostPizzas)
	r.GET("/pizza/:id", handler.GetPizzasById)
	r.DELETE("/pizza/:id", handler.DeletePizzaById)
	r.PUT("/pizza/:id", handler.UpdatePizzaById)

	r.POST("pizzas/:id/review", handler.AddReviewToPizza)

	r.Run(":8083")
}
