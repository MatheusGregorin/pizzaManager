package data

import (
	"encoding/json"
	"fmt"
	"os"
	"pizzaria/internal/models"
)

var Pizzas []models.Pizza

func LoadPizzas() {

	file, err := os.Open("data/data.json")

	if err != nil {
		fmt.Println("Erro ao abrir o arquivo")
		return
	}

	defer file.Close()

	decoder := json.NewDecoder(file)

	if err := decoder.Decode(Pizzas); err != nil {
		fmt.Println("Erro ao decodificar arquivo ", err)
	}
}

func SavePizzas() {

	file, err := os.Create("data/data.json")

	if err != nil {
		fmt.Println("Erro ao abrir o arquivo")
		return
	}

	defer file.Close()

	// Encode o arquivo JSON
	encoder := json.NewEncoder(file)

	fmt.Println("Encoder ", encoder)

	// Insere a lista ao arquivo
	if err := encoder.Encode(Pizzas); err != nil {
		fmt.Println("Erro ao codificar o JSON ", err)
	}
}
