package main

import "fmt"

func commandExplore(cfg *config, name string) error {
	locationResp, err := cfg.pokeapiClient.GetLocationData(name)
	if err != nil {
		return fmt.Errorf("error get location data: %w", err)
	}
	fmt.Printf("Exploring %s...\n", name)
	fmt.Println("Found Pokemon:")
	for _, encounters := range locationResp.PokemonEncounters {
		fmt.Printf(" - %s\n", encounters.Pokemon.Name)
	}
	return nil
}
