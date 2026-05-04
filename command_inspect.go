package main

import "fmt"

func commandInspect(cfg *config, name string) error {
	if pokemonResp, ok := cfg.pokedex[name]; ok {
		fmt.Printf("Name: %s\n", pokemonResp.Name)
		fmt.Printf("Height: %d\n", pokemonResp.Height)
		fmt.Printf("Weight: %d\n", pokemonResp.Weight)
		fmt.Println("Stats:")
		for _, s := range pokemonResp.Stats {
			fmt.Printf("  - %s: %d\n", s.Stat.Name, s.BaseStat)
		}
		fmt.Println("Types:")
		for _, t := range pokemonResp.Types {
			fmt.Printf("  - %s\n", t.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}
	return nil
}
