package main

import (
	"strings"
)

func cleanInput(text string) []string {
	var results []string
	text = strings.ToLower(text)
	results = strings.Fields(text)
	return results
}
