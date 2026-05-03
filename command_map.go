package main

import (
	"fmt"
)

func commandMapNext(cfg *config, name string) error {
	var url string
	if cfg.next == nil && cfg.previous == nil {
		url = "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
		// url = baseURL + "/api/v2/location-area/?offset=0&limit=20"
	} else if cfg.next == nil && cfg.previous != nil {
		fmt.Println("you're on the last page")
		return nil
	} else {
		url = *cfg.next
	}
	return commandMap(cfg, url)
}

func commandMapBack(cfg *config, name string) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	url := *cfg.previous
	return commandMap(cfg, url)
}

func commandMap(cfg *config, url string) error {

	locationsResp, err := cfg.pokeapiClient.ListLocation(url)
	if err != nil {
		return fmt.Errorf("error listing locations: %w", err)
	}

	cfg.next = locationsResp.Next
	cfg.previous = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}

	return nil
}
