package main

import (
	"strings"
)

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	output := strings.Fields(lowered)
	return output
}

func parseCommand(inputs []string) (command string, params string) {
	command = inputs[0]
	inputsLen := len(inputs)

	if (command == "explore" ||
			command == "catch" || 
			command == "inspect") && 
			inputsLen > 1 {
		return command, inputs[1]
	}

	return command, params
}
