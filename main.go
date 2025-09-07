package main

import (
	"fmt"
	"strings"
	"bufio"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	appState := &ApplicationState{}
	appState.InitState()

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanInput := cleanInput(input)
		if len(cleanInput) == 0 {
			fmt.Println("No command entered. Please try again.")
			continue
		}
		if _, ok := commands[cleanInput[0]]; !ok {
			fmt.Printf("Unknown command\n")
			continue
		}
		err := commands[cleanInput[0]].callback(appState, cleanInput[1:])

		if err != nil {
			fmt.Printf("Error executing {%s} command: %v\n", cleanInput[0], err)
		}
	}
}


func cleanInput(text string) [] string {
	split := strings.Split(text, " ")
	var final []string
	for _ , str := range split {
		trimmed := strings.Trim(str, " ")
		if trimmed != "" {
			final = append(final, strings.ToLower(trimmed))
		}
	}
	return final
}
