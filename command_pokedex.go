package main

import (
	"fmt"
)

func commandPokedex(c *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for pokemon := range c.caughtPokemon {
		fmt.Printf(" - %v\n", pokemon)
	}
	return nil
}
