package main

import (
	"errors"
	"fmt"
)

func commandInspect(c *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("you must provide a pokemon name")
	}
	name := args[0]
	value, ok := c.caughtPokemon[name]
	if !ok {
		fmt.Printf("You have not yet caught %v", name)
		return nil
	}
	fmt.Printf("Name: %s\n", value.Name)
	fmt.Printf("Height: %v\n", value.Height)
	fmt.Printf("Weight: %v\n", value.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range value.Stats {
		fmt.Printf(" - %v: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, types := range value.Types {
		fmt.Printf("- %v\n", types.Type.Name)
	}
	return nil
}
