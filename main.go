package main

import (
	"bufio"
	"fmt"
	"os"
	"math/rand"
	"time"
	"github.com/arey-dev/pokedex/internal/pokecache"
	"github.com/arey-dev/pokedex/internal/api"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	interval := 5 * time.Second

	cache := pokecache.NewCache(interval)

	config := Config{
		Cache: &cache,
		Pokedex: make(map[string]api.Pokemon),
	}

	commands := generateCommands()
	scanner :=  bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		
		userInput := scanner.Text()
		sanitizedInput := cleanInput(userInput)
	
		if len(sanitizedInput) == 0 {
			continue
		}

		command, params := parseCommand(sanitizedInput)

		executeCommand(command, params, commands, &config)

		if err := scanner.Err(); err != nil {
			fmt.Printf("Invalid input: %s\n", err)
		}
	}
}

