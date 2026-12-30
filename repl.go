package main

import (
	"bootdotdev/pokedexcli/pokecache"
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *config, args []string) error
}

type config struct {
	commands map[string]cliCommand
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanned := scanner.Scan()
		if !scanned {
			fmt.Println("Error reading input")
			os.Exit(1)
		}

		input := strings.Fields(strings.TrimSpace(scanner.Text()))
		if len(input) == 0 {
			continue
		}
		command := input[0]
		args := input[1:]

		executableCommand, exists := cfg.commands[command]
		if !exists {
			fmt.Println("Unknown command")
			err := commandHelp(cfg, []string{})
			if err != nil {
				return
			}
			continue
		}
		err := executableCommand.callback(cfg, args)
		if err != nil {
			fmt.Println("Error executing command:", err)
		}
	}
}

var cache = pokecache.NewCache(5 * time.Minute)
