package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func StartRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		// fmt.Printf("Your command was: %s\n", strings.ToLower(cleanInput(scanner.Text())[0]))
		if strings.ToLower(scanner.Text()) == "exit" {
			commandExit()
		}
	}
}

func commandExit() error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)

}
