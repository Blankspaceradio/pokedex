package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(c *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("you most provide a pokemon name")
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %v...\n", name)
	pokemon, err := c.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}
	CATCH_CONSTANT := 100
	thershold := pokemon.BaseExperience + CATCH_CONSTANT
	if rand.Intn(thershold) >= pokemon.BaseExperience {
		fmt.Printf("you caught %v...\n", name)
		c.caughtPokemon[pokemon.Name] = pokemon
	} else {
		fmt.Printf("you failed to catch %v...\n", name)
	}
	return nil

}
