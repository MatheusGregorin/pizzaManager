package repository

import (
	"pizzaria/internal/database"
	"pizzaria/internal/models"
)

func CreatePizza(pizza *models.Pizza) error {
	return database.DB.Create(pizza).Error
}

func GetAllPizzas() ([]models.Pizza, error) {
	var pizzas []models.Pizza
	err := database.DB.Find(&pizzas).Error
	return pizzas, err
}
