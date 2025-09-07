package main

import (
	"fmt"
	"os"
)

type cliCommand struct {
	name		string
	description	string
	callback	func(appState *ApplicationState, args []string) error
}

var commands map[string]cliCommand

func commandExit(state *ApplicationState, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(state *ApplicationState, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(state *ApplicationState, args []string) error {
	locations, err := state.NextPage()
	if err != nil {
		return err
	}
	for _, location := range locations {
		fmt.Println(location.Name)
	}

	return nil
}

func commandMapb(state *ApplicationState, args []string) error {
	locations, err := state.PreviousPage()
	if err != nil {
		return err
	}
	for _, location := range locations {
		fmt.Println(location.Name)
	}
	return nil	
}

func commandExplore(state *ApplicationState, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a location ID to explore")
	}

	pokemons, err := state.ExploreLocation(args[0])

	if err != nil {
		return err
	}

	for _, pokemons := range pokemons {
		fmt.Println(pokemons)
	}

	return nil
}

func commandCatch(state *ApplicationState, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a pokemon name to catch")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
	caught, err := state.CatchPokemon(args[0])
	
	if err != nil {
		return err
	}

	if caught {
		fmt.Printf("You caught a %s!\n", args[0])
	}

	return nil
}

func commandInspect(state *ApplicationState, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a pokemon name to inspect")
	}

	pokemon, exists := state.PokemonsBag[args[0]]
	if !exists {
		return fmt.Errorf("you have not yet caught a %s", args[0])
	}

	pokemon.PrintDetails()
	return nil
}

func commandPokedex(state *ApplicationState, args [] string) error {
	if len(state.PokemonsBag) == 0 {
		return fmt.Errorf("You have not caught any Pokémon yet.")
	}

	fmt.Println("Your Pokedex:")
	for name, _ := range state.PokemonsBag {
		fmt.Printf("- %s\n", name)
	}

	return nil
}

func init() {
	commands = map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Show available commands",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Displays 20 locations.\nEach subsequent call displays the next 20 locations.",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Displays 20 locations.\nEach subsequent call displays the previous 20 locations.",
			callback: commandMapb,
		},
		"explore": {
			name: "explore <area_name>",
			description: "Explore a location by its ID to see available Pokémon encounters.",
			callback: commandExplore,
		},
		"catch": {
			name: "catch <pokemon_name>",
			description: "Catch a Pokémon by its name.",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect <pokemon_name>",
			description: "Inspect a caught Pokémon to see its details.",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "List all caught Pokémon.",
			callback: commandPokedex,
		},
	}
}