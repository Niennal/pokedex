package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func CleanInput(text string) []string {
	return strings.Fields(text)
}

func StartRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		fmt.Printf("Your command was: %s\n", strings.ToLower(CleanInput(scanner.Text())[0]))
	}
}
