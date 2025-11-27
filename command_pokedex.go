package main

import (
	// "fmt"

	"fmt"

	"github.com/temir988/pokedexcli/internal/pokecache"
)

func commandPokedex(cfg *config, c *pokecache.Cache, _ string) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("Your Pokedex is empty")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for name, _ := range cfg.Pokedex {
		fmt.Printf(" - %s\n", name)
	}
	return nil
}
