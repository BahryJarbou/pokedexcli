package main

import "fmt"

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid command form, use 'inspect <POKEMON NAME>'")
	}
	pokemonName := args[0]
	pokemon, ok := cfg.caughtPokemon[pokemonName]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)

	}
	// fmt.Printf("  -hp: %d\n", pokemon.Stats[0].BaseStat)
	// fmt.Printf("  -attack: %d\n", pokemon.Stats[1].BaseStat)
	// fmt.Printf("  -defense: %d\n", pokemon.Stats[2].BaseStat)
	// fmt.Printf("  -special-attack: %d\n", pokemon.Stats[3].BaseStat)
	// fmt.Printf("  -special-defense: %d\n", pokemon.Stats[4].BaseStat)
	// fmt.Printf("  -speed: %d\n", pokemon.Stats[5].BaseStat)
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  -%s\n", t.Type.Name)

	}
	return nil
}
