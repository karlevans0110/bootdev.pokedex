package main

import "fmt"

func commandInspect(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a pokemon name")
	}
	name := args[0]

	stats, ok := caughtPokemons[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", stats.Name)
	fmt.Printf("Height: %d\n", stats.Height)
	fmt.Printf("Weight: %d\n", stats.Weight)
	fmt.Println("Stats:")
	for _, stat := range stats.Stats {
		fmt.Printf("  - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typ := range stats.Types {
		fmt.Printf("  - %s\n", typ.Type.Name)
	}
	return nil
}
