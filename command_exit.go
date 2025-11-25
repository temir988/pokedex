package main

import (
	"fmt"
	"os"

	"github.com/temir988/pokedexcli/internal/pokecache"
)

func commandExit(cfg *config, c *pokecache.Cache, _ string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
