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

const ENDPOINT = "https://pokeapi.co/api/v2/location-area"

func GetAreas(pageUrl *string, cache *pokecache.Cache) (LocationAreaResponse, error) {
	url := ENDPOINT + "?offset=0&limit=20"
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
