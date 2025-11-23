package main

import (
	"os"
	"fmt"
	"encoding/json"
	"math/rand"
	"github.com/arey-dev/pokedex/internal/api"
	"github.com/arey-dev/pokedex/internal/pokecache"
)

type Config struct {
	Next 			string
	Previous	string
	Cache			*pokecache.Cache
	Pokedex		map[string]api.Pokemon
}

type cliCommand struct {
	name 				string
	description string
	callback 		func(*Config, string) error
}

func generateCommands() map[string]cliCommand {
	commandMap := map[string]cliCommand{
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: commandHelp,
		},
		"exit": {
			name: "exit",
			description: "Exit the  Pokedex",
			callback: commandExit,
		},
		"map": {
			name: "map",
			description: "Displays the next 20 location areas",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Displays the previous 20 location areas",
			callback: commandMapb,
		},
		"explore": {
			name: "explore <area_name>",
			description: "Lists all the pokemon located in the area",
			callback: commandExplore,
		},
		"catch": {
			name: "catch <pokomon_name>",
			description: "Catches a pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect <pokemon_name>",
			description: "displays the info of the pokemon in the pokedex",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "lists all the caught pokemon",
			callback: commandPokedex,
		},
	}

	return commandMap
}

func executeCommand(name string, params string, commands map[string]cliCommand, c *Config) {
	command, ok := commands[name]
	
	if !ok { 
		fmt.Println("Unknown command")
		return
	}

	err := command.callback(c, params)

	if err != nil {
		fmt.Printf("Error: %s\n", err)
	}
}


func commandExit(_ *Config, _ string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *Config, _ string) error {
	commands := generateCommands()


	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for name, command := range commands {
		fmt.Printf("%s: %s\n", name, command.description)
	}

	return nil
}

func commandMap(c *Config, _ string) error {

	url := "https://pokeapi.co/api/v2/location-area"

	if c.Next != "" {
		url = c.Next
	}

	data, exists := c.Cache.Get(url)

	var areaLocations api.PaginatedResult

	if exists {
		if err := json.Unmarshal(data, &areaLocations); err != nil {
			return fmt.Errorf("wtf1: %s", err)
		}
	} else {
		result, err := api.GetAreaLocations(url)

		if err != nil {
			return fmt.Errorf("wtf2: %s", err)
		}

		jsonData, err := json.Marshal(result)

		if err != nil {
			return fmt.Errorf("wtf3: %s", err)
		}

		areaLocations = result
		if areaLocations.Previous == "" {
			url = fmt.Sprintf("%s?offset=0&limit=20", url)
		}
		c.Cache.Add(url, jsonData)
	}

	c.Previous = areaLocations.Previous
	c.Next = areaLocations.Next

	for _, result := range areaLocations.Results {
		fmt.Printf("%s\n", result.Name)
	}

	return nil
}

func commandMapb (c *Config, _ string) error {
	if c.Next == "" || c.Previous == "" {
		fmt.Println("You're on the first page")
		return nil
	}

	data, exists := c.Cache.Get(c.Previous)

	var areaLocations api.PaginatedResult
	if exists {
		if err := json.Unmarshal(data, &areaLocations); err != nil {
			return err
		}
	} else {
		result, err := api.GetAreaLocations(c.Previous)

		if err != nil {
	 		return err
		}

		jsonData, err := json.Marshal(result)
		areaLocations = result
		c.Cache.Add(c.Previous, jsonData)
	}

	c.Previous = areaLocations.Previous
	c.Next = areaLocations.Next

	for _, result := range areaLocations.Results {
		fmt.Printf("%s\n", result.Name)
	}

	return nil
}

func commandExplore(c *Config, area_name string) error {
	if area_name == "" {
		fmt.Println("<area_name> missing")
		return nil
	}

	fmt.Printf("Exploring %s\n", area_name)
	
	url := fmt.Sprintf("%s/%s", "https://pokeapi.co/api/v2/location-area", area_name)

	data, exists := c.Cache.Get(url)

	var locationArea api.LocationArea
	if exists {
		if err := json.Unmarshal(data, &locationArea); err != nil {
			return err
		}
	} else {
		result, err := api.GetAreaLocation(url)

		if err != nil {
	 		return err
		}

		jsonData, err := json.Marshal(result)
		locationArea = result
		c.Cache.Add(url, jsonData)
	}

	fmt.Printf("%s\n", "Found Pokemon:")
	for _, result := range locationArea.PokemonEncounters {
		fmt.Printf("- %s\n", result.Pokemon.Name)
	}

	return nil
}

func commandCatch(c *Config, pokemon_name string) error {
	if pokemon_name == "" {
		fmt.Println("<pokemon_name> missing")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon_name)

	url := fmt.Sprintf("%s/%s", "https://pokeapi.co/api/v2/pokemon", pokemon_name)

	data, exists := c.Cache.Get(url)

	var pokemon api.Pokemon
	if exists {
		if err := json.Unmarshal(data, &pokemon); err != nil {
			return err
		}
	} else {
		result, err := api.GetPokemon(url)

		if err != nil {
			return err
		}

		jsonData, err := json.Marshal(result)
		pokemon = result
		c.Cache.Add(url, jsonData)
	}

	base_exp := pokemon.BaseExperience

	r := rand.Intn(base_exp)
	k := 10

	if r < k {
		c.Pokedex[pokemon_name] = pokemon
		fmt.Printf("%s was caught!\n", pokemon_name)
	} else {
		fmt.Printf("%s escaped!\n", pokemon_name)
	}

	return nil
} 

func commandInspect(c *Config, pokemon_name string) error {
	pokemon, catched := c.Pokedex[pokemon_name]
	
	if !catched {
		fmt.Println("pokemon not yet caught")
		return nil
	}

	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  - %v: %v\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, typ := range pokemon.Types {
		fmt.Printf("  - %v\n", typ.Type.Name)
	}

	return nil
}

func commandPokedex(c *Config, _ string) error {
	fmt.Println("Your Pokedex:")
	for pokemon := range c.Pokedex {
		fmt.Printf("  - %v\n", pokemon)
	}
	return nil
}
