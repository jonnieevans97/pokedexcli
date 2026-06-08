package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/jonnieevans97/pokedexcli/internal/pokeapi"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	pokeClient := pokeapi.NewClient(5*time.Second, time.Second*5)
	cfg := config{pokeapiClient: pokeClient, caughtPokemon: make(map[string]pokeapi.Pokemon)}

	for {
		fmt.Print("Pokedex >")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		userCommand := cleanedInput[0]
		command, exists := getCommands()[userCommand]
		if exists {
			err := command.callback(&cfg, cleanedInput[1:]...)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
