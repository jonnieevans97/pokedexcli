package main

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/jonnieevans97/pokedexcli/internal/pokeapi"
)

func cleanInput(text string) []string {
	lowercase := strings.ToLower(text)
	return strings.Fields(lowercase)
}

func commandExit(c *config, args ...string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	commandMap := getCommands()
	for _, command := range commandMap {
		msg := fmt.Sprintf("%s: %s", command.name, command.description)
		fmt.Println(msg)
	}
	return nil
}

func commandMap(c *config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if c.Next != nil {
		url = *c.Next
	}
	data, locateErr := c.pokeapiClient.ListLocations(url)
	if locateErr != nil {
		return locateErr
	}
	c.Previous = c.Next
	c.Next = data.Next
	for _, item := range data.Results {
		fmt.Println(item.Name)
	}
	return nil
}

func commandMapb(c *config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	if c.Previous == nil {
		fmt.Println("you're on the first page")
	} else {
		url = *c.Previous

		data, locateErr := c.pokeapiClient.ListLocations(url)
		if locateErr != nil {
			return locateErr
		}
		c.Next = data.Next
		c.Previous = data.Previous
		for _, item := range data.Results {
			fmt.Println(item.Name)
		}
	}
	return nil
}

func commandExplore(c *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("no location provided")
	}
	area := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + area
	data, err := c.pokeapiClient.GetLocation(url)
	if err != nil {
		return err
	}
	for _, pokemon := range data.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}
	return nil
}

func commandCatch(c *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("No Pokemon specified")
	}
	pokemon := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon
	data, err := c.pokeapiClient.GetPokemon(url)
	if err != nil {
		return err
	}
	chance := rand.Intn(700)
	if chance > data.BaseExp {
		fmt.Printf("%s was caught!\n", pokemon)
		c.caughtPokemon[pokemon] = data
		fmt.Println("You may now inspect it with the inspect command.")
		return nil
	}
	fmt.Printf("%s escaped!\n", pokemon)
	return nil
}

func commandInspect(c *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("No Pokemon specified")
	}
	inspectPokemon := args[0]
	detailPokemon, exists := c.caughtPokemon[inspectPokemon]
	if !exists {
		fmt.Println("you have not caught that pokemon")
	} else {
		fmt.Printf("Name: %s\n", detailPokemon.Name)
		fmt.Printf("Height: %d\n", detailPokemon.Height)
		fmt.Printf("Weight: %d\n", detailPokemon.Weight)
		fmt.Println("Stats:")
		for _, stat := range detailPokemon.Stats {
			fmt.Printf(" -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, types := range detailPokemon.Types {
			fmt.Printf(" -%s\n", types.Type.Name)
		}
	}
	return nil
}

func commandPokedex(c *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range c.caughtPokemon {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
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
			description: "Displays location names",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous page of location names",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays Pokemon in a given area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Provides details on a Pokemon that has been caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists all the Pokemon that have been caught",
			callback:    commandPokedex,
		},
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(c *config, args ...string) error
}

type config struct {
	Next          *string
	Previous      *string
	pokeapiClient pokeapi.Client
	caughtPokemon map[string]pokeapi.Pokemon
}
