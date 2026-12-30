package main

import "fmt"

func commandPokedex(cfg *config, args []string) error {
	fmt.Println("Your Pokedex:")
	if len(caughtPokemons) == 0 {
		fmt.Println("  You haven't caught any pokemons yet.")
		return nil
	}
	for name := range caughtPokemons {
		fmt.Printf("  - %s\n", name)
	}
	return nil
}
