package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/temir988/pokedexcli/internal/pokecache"
)

type LocationAreaResponse struct {
	Count    int               `json:"count"`
	Next     *string           `json:"next"`
	Previous *string           `json:"previous"`
	Results  []LocationAreaRef `json:"results"`
}

type LocationAreaRef struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationDetails struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"pokemon"`
	VersionDetails []struct {
		EncounterDetails []struct {
			Chance          int   `json:"chance"`
			ConditionValues []any `json:"condition_values"`
			MaxLevel        int   `json:"max_level"`
			Method          struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"method"`
			MinLevel int `json:"min_level"`
		} `json:"encounter_details"`
		MaxChance int `json:"max_chance"`
		Version   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"version"`
	} `json:"version_details"`
}

const ENDPOINT = "https://pokeapi.co/api/v2/"

func GetAreas(pageUrl *string, cache *pokecache.Cache) (LocationAreaResponse, error) {
	url := ENDPOINT + "location-area?offset=0&limit=20"
	if pageUrl != nil {
		url = *pageUrl
	}
	data, ok := cache.Get(url)
	if !ok {
		fmt.Println("Dont found cache data, making request to: ", url)
		res, err := http.Get(url)
		if err != nil {
			return LocationAreaResponse{}, err
		}
		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return LocationAreaResponse{}, err
		}
		cache.Add(url, data)
	}

	var result LocationAreaResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return LocationAreaResponse{}, err
	}

	return result, nil
}

func GetLocationDetails(pokeName string, cache *pokecache.Cache) ([]PokemonEncounter, error) {
	url := fmt.Sprintf("%s/location-area/%s", ENDPOINT, pokeName)
	data, ok := cache.Get(url)
	if !ok {
		fmt.Println("Dont found cache data, making request to: ", url)
		res, err := http.Get(url)
		if err != nil {
			return []PokemonEncounter{}, err
		}
		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return []PokemonEncounter{}, err
		}
		cache.Add(url, data)
	}
	var result LocationDetails
	if err := json.Unmarshal(data, &result); err != nil {
		return []PokemonEncounter{}, err
	}

	return result.PokemonEncounters, nil
}

func CatchPokemon(name string, cache *pokecache.Cache) (Pokemon, error) {
	url := ENDPOINT + "pokemon/" + name
	data, ok := cache.Get(url)
	if !ok {
		fmt.Println("Dont found cache data, making request to: ", url)
		res, err := http.Get(url)
		if err != nil {
			return Pokemon{}, err
		}
		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return Pokemon{}, err
		}
		cache.Add(url, data)
	}
	var result Pokemon
	if err := json.Unmarshal(data, &result); err != nil {
		return Pokemon{}, err
	}

	return result, nil
}
