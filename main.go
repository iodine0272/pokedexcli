package main

import (
	"time"

	"github.com/iodine0272/pokedexcli/internal/pokeapi"
)

const (
	requesTimeout = 5 * time.Second
	cacheTimeout  = 10 * time.Second
)

func main() {
	pokeClient := pokeapi.NewClient(requesTimeout, cacheTimeout)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex:       pokedex{},
	}
	startRepl(cfg)
}
