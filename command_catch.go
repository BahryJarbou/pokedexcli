package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid command form, use 'catch <POKEMON NAME>'")
	}
	pokemonName := args[0]
	if _, ok := cfg.caughtPokemon[pokemonName]; ok {
		fmt.Printf("%s is already caught\n", pokemonName)
		return nil
	}
	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	// fmt.Printf("Pokemon base experience: %d\n", pokemon.BaseExperience)
	randScore := rand.Intn(620)
	// fmt.Printf("score achieved: %d\n", randScore)
	successScore := randScore - pokemon.BaseExperience
	if successScore > 0 {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.caughtPokemon[pokemon.Name] = pokemon
		return nil
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
		return nil
	}

}
