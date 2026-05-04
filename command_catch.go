package main

import (
	"fmt"
	"math/rand"
	"time"
)

func commandCatch(cfg *config, name string) error {
	pokemonResp, err := cfg.pokeapiClient.CatchPokemon(name)
	if err != nil {
		return fmt.Errorf("error catching pokemon: %w", err)
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonResp.Name)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	if r.Float64() > 0.5 {
		fmt.Printf("%s was caught!\n", name)
		cfg.pokedex[name] = pokemonResp
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
	return nil
}
