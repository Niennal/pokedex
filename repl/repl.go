package repl

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	pokecache "codeberg.org/bootDev/pokedex/internal"
)

const red = "\033[31m"
const reset = "\033[0m"
const mapAPI = "https://pokeapi.co/api/v2/location-area/"

type cliCommand struct {
	name        string
	description string
	callback    func(c *config) error
}
type config struct {
	Previous  *string
	Next      *string
	Direction *string
	ReplCache *pokecache.Cache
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
		Next:      nil,
		Previous:  nil,
		Direction: nil,
		ReplCache: pokecache.NewCache(5 * time.Second),
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(red + "Pokedex > " + reset)
		scanner.Scan()
		// fmt.Printf("Your command was: %s\n", strings.ToLower(cleanInput(scanner.Text())[0]))
		if command, ok := getCommandMap()[strings.ToLower(cleanInput(scanner.Text())[0])]; ok {
			// fmt.Printf("La commande appelée est : %s\n", command.name)
			command.callback(cfg)
			// fmt.Println(fmt.Sprintf("retour après fonction : %s", *cfg.Next))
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
	var bodyByte []byte
	var ok bool
	urlToUse := ""
	switch *c.Direction {
	case "forward":
		urlToUse = *c.Next
	case "backward":
		if c.Previous == nil {
			fmt.Println("you're on the first page")
			return fmt.Errorf("you're on the first page")
		}
		urlToUse = *c.Previous
	default:
		fmt.Println("Travel direction is incorrect")
		return fmt.Errorf("Travel direction is incorrect")
	}

	if bodyByte, ok = c.ReplCache.Get(urlToUse); ok {
		log.Println("data present in cache")
	} else {
		log.Println("data absent from cache")
		res, err := http.Get(urlToUse)
		if err != nil {
			fmt.Println(err)
			return err
		}
		defer res.Body.Close()
		bodyByte, err = io.ReadAll(res.Body)
		if err != nil {
			fmt.Println(err)
			return err
		}
		c.ReplCache.Add(urlToUse, bodyByte)
	}
	err := json.Unmarshal(bodyByte, &result)
	if err != nil {
		return err
	}
	c.Next = result.Next
	c.Previous = result.Previous
	for _, v := range result.Results {
		fmt.Println(v.Name)
	}
	return nil
}

func commandMap(c *config) error {
	url := mapAPI
	dir := "forward"
	if c.Next == nil {
		c.Next = &url
	}
	c.Direction = &dir
	return mapMove(c)
}

func commandMapb(c *config) error {
	dir := "backward"
	c.Direction = &dir
	return mapMove(c)
}
