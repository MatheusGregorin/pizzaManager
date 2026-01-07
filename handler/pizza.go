package handler

import (
	"net/http"
	"pizzaria/internal/data"
	"pizzaria/internal/models"
	"pizzaria/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetPizzas(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"sucess": true,
		"data":   data.Pizzas,
	})
}

func PostPizzas(ctx *gin.Context) {

	var newPizza models.Pizza

	if err := ctx.ShouldBindJSON(&newPizza); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"erro": err.Error()})
		return
	}

	if err := service.ValidadePizzaPrice(&newPizza); err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	newPizza.ID = len(data.Pizzas) + 1

	data.Pizzas = append(data.Pizzas, newPizza)

	data.SavePizzas()
}

func GetPizzasById(ctx *gin.Context) {

	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(400, gin.H{
			"erro": err.Error(),
		})
		return
	}

	for _, p := range data.Pizzas {
		if p.ID == id {
			ctx.JSON(200, gin.H{
				"success": true,
				"data":    p,
			})
			return
		}
	}

	ctx.JSON(200, gin.H{
		"success": false,
		"data":    nil,
	})
}

func DeletePizzaById(ctx *gin.Context) {

	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(404, gin.H{
			"message": err.Error(),
			"success": false,
			"data":    nil,
		})
		return
	}

	for i, p := range data.Pizzas {
		if p.ID == id {
			data.Pizzas = append(data.Pizzas[:i], data.Pizzas[i+1:]...)
			data.SavePizzas()

			ctx.JSON(200, gin.H{
				"message": "Pizza deletada.",
				"success": true,
				"data":    nil,
			})
		}
	}
}

func UpdatePizzaById(ctx *gin.Context) {
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(404, gin.H{
			"message": err.Error(),
			"success": false,
			"data":    nil,
		})
		return
	}

	var updatedPizza models.Pizza

	if err := ctx.ShouldBindJSON(&updatedPizza); err != nil {
		ctx.JSON(400, gin.H{"erro": err.Error()})
		return
	}

	if err := service.ValidadePizzaPrice(&updatedPizza); err != nil {
		ctx.JSON(404, gin.H{"erro": err.Error()})
		return
	}

	for i, p := range data.Pizzas {
		if p.ID == id {
			data.Pizzas[i] = updatedPizza
			data.Pizzas[i].ID = id
			data.SavePizzas()

			ctx.JSON(200, gin.H{
				"message": "Pizza alterada.",
				"success": true,
				"data":    data.Pizzas[i],
			})
			return
		}
	}

	ctx.JSON(404, gin.H{"message": "Pizza não encontrada."})
}
