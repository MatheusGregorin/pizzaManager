package service

import (
	"errors"
	"pizzaria/internal/models"
)

func ValidadePizzaPrice(pizza *models.Pizza) error {
	if pizza.Price < 0 {
		return errors.New("o preço da pizza não pode ser menor que zero")
	}

	return nil
}
