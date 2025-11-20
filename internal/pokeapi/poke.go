package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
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

func GetAreas(pageUrl *string) (LocationAreaResponse, error) {
	url := ENDPOINT
	if pageUrl != nil {
		url = *pageUrl
	}
	res, err := http.Get(url)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	var result LocationAreaResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return LocationAreaResponse{}, err
	}

	return result, nil
}
