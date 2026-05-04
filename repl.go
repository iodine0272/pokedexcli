package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/iodine0272/pokedexcli/internal/pokeapi"
)

type pokedex map[string]pokeapi.RespPokemon

type config struct {
	pokeapiClient pokeapi.Client
	next          *string
	previous      *string
	pokedex       pokedex
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()

		tokens := cleanInput(input) // continue if the len(tokens) ==0 ?
		commandName := tokens[0]
		name := ""

		if command, ok := getCommands()[commandName]; ok {
			if len(tokens) > 1 {
				name = tokens[1]
			}
			command.callback(cfg, name)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapNext,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Explore locations",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all Pokedex entries",
			callback:    commandPokedex,
		},
	}
}
