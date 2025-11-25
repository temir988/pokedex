package main

import (
	"fmt"

	"github.com/temir988/pokedexcli/internal/pokeapi"
	"github.com/temir988/pokedexcli/internal/pokecache"
)

func commandMap(cfg *config, cache *pokecache.Cache, _ string) error {
	data, err := pokeapi.GetAreas(cfg.Next, cache)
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
