package main

import (
	"fmt"

	"github.com/temir988/pokedexcli/internal/pokecache"
)

func commandHelp(cfg *config, c *pokecache.Cache, _ string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}
