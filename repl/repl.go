package repl

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const mapAPI = "https://pokeapi.co/api/v2/location-area/"

type cliCommand struct {
	name        string
	description string
	callback    func(c *config) error
}
type config struct {
	Previous  int
	Next      int
	Direction string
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
		"map": {
			name:        "map",
			description: "Returns the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Returns the previous 20 locations",
			callback:    commandMapb,
		},
	}
	return commandMap
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func StartRepl() {
	cfg := &config{
		Next:      1,
		Previous:  0,
		Direction: "forward",
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		// fmt.Printf("Your command was: %s\n", strings.ToLower(cleanInput(scanner.Text())[0]))
		if command, ok := getCommandMap()[strings.ToLower(cleanInput(scanner.Text())[0])]; ok {
			fmt.Printf("La commande appelée est : %s\n", command.name)
			command.callback(cfg)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func commandExit(c *config) error {
	/* 	if c != nil {
		return fmt.Errorf("Why did you give me a pointer !")
	} */
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	/* 	if c != nil {
		return fmt.Errorf("Why did you give me a pointer !")
	} */
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, v := range getCommandMap() {
		output := v.name + " " + v.description
		fmt.Println(output)
	}
	return nil
}

func mapMove(c *config) error {
	var result MapApiJson
	for i := 0; i < 20; i++ {
		idToUse := ""
		switch c.Direction {
		case "forward":
			idToUse = strconv.Itoa(c.Next)
			c.Next += 1
			c.Previous += 1
		case "backward":
			if c.Previous < 20 {
				fmt.Println("you're on the first page")
				return fmt.Errorf("you're on the first page")
			}
			idToUse = strconv.Itoa(c.Previous)
			c.Next -= 1
			c.Previous -= 1
		default:
			return fmt.Errorf("Travel direction is incorrect")
		}
		res, err := http.Get(mapAPI + idToUse)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		decoder := json.NewDecoder(res.Body)
		err = decoder.Decode(&result)
		if err != nil {
			return err
		}
		fmt.Println(result.Name)
	}
	return nil
}

func commandMap(c *config) error {
	c.Direction = "forward"
	return mapMove(c)
}

func commandMapb(c *config) error {
	c.Direction = "backward"
	return mapMove(c)
}
