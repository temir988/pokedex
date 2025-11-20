package main

import (
	"fmt"

	"github.com/temir988/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config) error {
	data, err := pokeapi.GetAreas(cfg.Next)
	if err != nil {
		return err
	}
	cfg.Next = data.Next
	cfg.Previous = data.Previous

	for _, location := range data.Results {
		fmt.Println(location.Name)
	}
	return nil
}
