package main

import (
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid command form, use 'explore <AREANAME>'")
	}
	areaname := args[0]
	location, err := cfg.pokeapiClient.ExploreLocation(areaname)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", areaname)
	fmt.Println("Found Pokemon:")
	for _, pokemon := range location.PokemonEncounters {
		fmt.Printf("- %s\n", pokemon.Pokemon.Name)
	}

	return nil
}
