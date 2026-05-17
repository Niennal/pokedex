package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getCommandMap() map[string]cliCommand {
	var commandMap = map[string]cliCommand{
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
	}
	return commandMap
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func StartRepl() {

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		// fmt.Printf("Your command was: %s\n", strings.ToLower(cleanInput(scanner.Text())[0]))
		if command, ok := getCommandMap()[strings.ToLower(cleanInput(scanner.Text())[0])]; ok {
			fmt.Printf("La commande appelée est : %s\n", command.name)
			command.callback()
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func commandExit() error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return fmt.Errorf("Exited with code 0")
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, v := range getCommandMap() {
		output := v.name + " " + v.description
		fmt.Println(output)
	}
	return fmt.Errorf("help done")
}
