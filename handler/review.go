package handler

import (
	"fmt"
	"net/http"
	"pizzaria/internal/data"
	"pizzaria/internal/models"
	"pizzaria/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AddReviewToPizza(ctx *gin.Context) {
	pizzaId, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": err.Error(),
		})
		return
	}

	fmt.Println("ID ", pizzaId)

	var newReview models.Review
	if err := ctx.ShouldBindJSON(&newReview); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": err.Error(),
		})
		return
	}

	fmt.Println("Review ", newReview)

	if err := service.ValidateRatingReview(newReview); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	if err := service.ValidateRatingReview(newReview); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	for i, p := range data.Pizzas {
		if p.ID == pizzaId {
			data.Pizzas[i].Review = append(data.Pizzas[i].Review, newReview)

			data.SavePizzas()

			ctx.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    data.Pizzas[i],
			})
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{
		"erro": "Pizza não encontrada",
	})
}
