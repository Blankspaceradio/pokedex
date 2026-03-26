package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleaned := cleanInput(input)
		commands := getCommands()
		if len(cleaned) != 0 {
			command, ok := commands[cleaned[0]]
			if ok {
				args := []string{}
				if len(cleaned) > 1 {
					args = cleaned[1:]
				}
				err := command.callback(cfg, args...)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}

func cleanInput(text string) []string {
	var results []string
	text = strings.ToLower(text)
	results = strings.Fields(text)
	return results
}
