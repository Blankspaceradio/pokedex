package main

import (
	"errors"
	"fmt"
)

func commandExplore(c *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("you must provide a locaiton name")
	}
	name := args[0]
	pokemons, err := c.pokeapiClient.GetLocation(name)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, enc := range pokemons.PokemonEncounters {
		fmt.Printf("- %v\n", enc.Pokemon.Name)
	}
	return nil

}
