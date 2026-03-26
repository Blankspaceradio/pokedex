package main

import (
	"fmt"
	"os"

	"github.com/Blankspaceradio/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	pokeapiClient        pokeapi.Client
	nextLocationsURL     *string
	previousLocationsURL *string
	caughtPokemon        map[string]pokeapi.Pokemon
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
			description: "Displays 20 names of locations in Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 names of locations in Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "shows pokemon in area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "shows all caught pokemon",
			callback:    commandPokedex,
		},
	}
}

func commandExit(c *config, d ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, d ...string) error {
	fmt.Println(`Welcome to the Pokedex!
	Usage:
	
	help: Displays a help message
	exit: Exit the Pokedex
	map: Display 20 names of locations in Pokemon world
	mapb: Display the pervious 20 names of locations in Pokemon world`)
	return nil
}

func commandMap(c *config, d ...string) error {
	resp, err := c.pokeapiClient.ListLocations(c.nextLocationsURL)
	if err != nil {
		return err
	}
	c.nextLocationsURL = resp.Next
	c.previousLocationsURL = resp.Previous

	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
func commandMapb(c *config, d ...string) error {
	if c.previousLocationsURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	resp, err := c.pokeapiClient.ListLocations(c.previousLocationsURL)

	if err != nil {
		return err
	}
	c.nextLocationsURL = resp.Next
	c.previousLocationsURL = resp.Previous

	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
