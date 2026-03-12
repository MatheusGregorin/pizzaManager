package handler

import (
	"net/http"
	"os"
	"pizzaria/internal/data"
	"pizzaria/internal/models"
	"pizzaria/internal/repository"
	"pizzaria/internal/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type LoginRequest struct {
	UserID string `json:"id" binding:"required"`
}

func GenerateJWT(ctx *gin.Context) {

	var req LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"erro": err.Error()})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": req.UserID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // Expira em 24h
	})

	var jwtKey = []byte(os.Getenv("TOKEN_JWT"))
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"type":       "Bearer",
		"token":      tokenString,
		"expired_in": time.Now().Add(time.Hour * 24).Unix(),
	})
}

func GetPizzas(ctx *gin.Context) {

	pizzas, err := repository.GetAllPizzas()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"sucess": true,
		"data":   pizzas,
	})
}

func PostPizzas(ctx *gin.Context) {

	var newPizza models.Pizza

	if err := ctx.ShouldBindJSON(&newPizza); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"erro": err.Error()})
		return
	}

	newPizza.UUID = uuid.New().String()

	if err := service.ValidadePizzaPrice(&newPizza); err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	Err := repository.CreatePizza(&newPizza)

	if Err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"erro": Err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    newPizza,
	})
	return
}

func GetPizzasById(ctx *gin.Context) {

	idParam := ctx.Param("id")

	_, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(400, gin.H{
			"erro": err.Error(),
		})
		return
	}

	for _, p := range data.Pizzas {
		if p.UUID == idParam {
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

	_, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(404, gin.H{
			"message": err.Error(),
			"success": false,
			"data":    nil,
		})
		return
	}

	for i, p := range data.Pizzas {
		if p.UUID == idParam {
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

	_, err := strconv.Atoi(idParam)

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
		if p.UUID == idParam {
			data.Pizzas[i] = updatedPizza
			data.Pizzas[i].UUID = p.UUID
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
