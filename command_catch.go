package main

import (
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/temir988/pokedexcli/internal/pokeapi"
	"github.com/temir988/pokedexcli/internal/pokecache"
)

func commandCatch(cfg *config, c *pokecache.Cache, name string) error {
	if name == "" {
		return errors.New("you must provide a location name")
	}
	_, ok := cfg.Pokedex[name]
	if ok {
		fmt.Printf("%s was already caught", name)
		fmt.Println()
		return nil
	}
	title := fmt.Sprintf("Throwing a Pokeball at %s...", name)
	fmt.Println(title)
	pokemon, err := pokeapi.CatchPokemon(name, c)
	if err != nil {
		return err
	}
	fmt.Println()
	isCatched := tryToWin(pokemon.BaseExperience)
	if isCatched {
		fmt.Printf("%s was caught!\n", name)
		fmt.Println("You may now inspect it with the inspect command.")
		cfg.Pokedex[name] = pokemon
	} else {
		fmt.Printf("%s escaped!", name)
	}
	fmt.Println()

	return nil
}

func tryToWin(exp int) bool {
	maxExp := 200
	chanceToWin := 80 - int(float64(exp)/float64(maxExp)*60)

	// Clamp between 20-80
	chanceToWin = max(20, min(80, chanceToWin))

	roll := rand.IntN(100) // 0-99
	return roll < chanceToWin
}
