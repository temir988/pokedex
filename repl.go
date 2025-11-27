package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/temir988/pokedexcli/internal/pokeapi"
	"github.com/temir988/pokedexcli/internal/pokecache"
)

func startRepl() {
	reader := bufio.NewScanner(os.Stdin)
	cfg := config{
		Pokedex: make(map[string]pokeapi.Pokemon),
	}
	cache := pokecache.NewCache(300 * time.Second)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		var param string
		if len(words) > 1 {
			param = words[1]
		}

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(&cfg, &cache, param)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

type config struct {
	Next     *string
	Previous *string
	Pokedex  map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, c *pokecache.Cache, p string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "get next list of location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map back",
			description: "get prev list of location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <location>",
			description: "explore provided location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <name>",
			description: "try to catch provided pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <name>",
			description: "show stat of pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "show all pokemos that you have",
			callback:    commandPokedex,
		},
	}
}
