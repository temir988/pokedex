package main

import (
	"errors"
	"fmt"

	"github.com/temir988/pokedexcli/internal/pokeapi"
	"github.com/temir988/pokedexcli/internal/pokecache"
)

func commandExplore(cfg *config, c *pokecache.Cache, location string) error {
	if len(location) == 0 {
		return errors.New("you must provide a location name")
	}
	title := fmt.Sprintf("Exploring %s...", location)
	fmt.Println(title)
	data, err := pokeapi.GetLocationDetails(location, c)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, val := range data {
		name := fmt.Sprintf("- %v", val.Pokemon.Name)
		fmt.Println(name)
	}
	return nil
}
