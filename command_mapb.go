package main

import (
	"fmt"

	"github.com/temir988/pokedexcli/internal/pokeapi"
)

func commandMapb(cfg *config) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	data, err := pokeapi.GetAreas(cfg.Previous)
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
