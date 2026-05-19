package repl

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	pokecache "codeberg.org/bootDev/pokedex/internal"
)

const red = "\033[31m"
const reset = "\033[0m"
const mapAPI = "https://pokeapi.co/api/v2/location-area/"
const pokeAPI = "https://pokeapi.co/api/v2/pokemon/"

type cliCommand struct {
	name        string
	description string
	callback    func(c *config) error
	parameter   bool
}
type config struct {
	Previous  *string
	Next      *string
	Direction *string
	ReplCache *pokecache.Cache
	Flag      *string
	Pokedex   map[string]PokemonJson
}

func getCommandMap() map[string]cliCommand {
	var commandMap = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
			parameter:   false,
		},
		"help": {
			name:        "help",
			description: "Print a description of every commands",
			callback:    commandHelp,
			parameter:   false,
		},
		"map": {
			name:        "map",
			description: "Print the next 20 locations",
			callback:    commandMap,
			parameter:   false,
		},
		"mapb": {
			name:        "mapb",
			description: "Print the previous 20 locations",
			callback:    commandMapb,
			parameter:   false,
		},
		"explore": {
			name:        "explore",
			description: "Print the pokemons that can be captured in a location. Requires a location as parameter !",
			callback:    commandExplore,
			parameter:   true,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to capture a Pokemon. Requires a pokemon name as parameter",
			callback:    commandCatch,
			parameter:   true,
		},
		"inspect": {
			name:        "inspect",
			description: "Print all the informations of a previously caught pokemon",
			callback:    commandInspect,
			parameter:   true,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Print all the previously caught pokemons",
			callback:    commandPokedex,
			parameter:   false,
		},
	}
	return commandMap
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func StartRepl() {
	var prompt []string
	cfg := &config{
		Next:      nil,
		Previous:  nil,
		Direction: nil,
		ReplCache: pokecache.NewCache(5 * time.Second),
		Flag:      nil,
		Pokedex:   make(map[string]PokemonJson),
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(red + "Pokedex > " + reset)
		scanner.Scan()
		prompt = cleanInput(scanner.Text())
		if command, ok := getCommandMap()[strings.ToLower(prompt[0])]; ok {
			log.Println(command.parameter)
			if command.parameter {
				if len(prompt) > 1 {
					log.Println("passed parameter check")
					flag := strings.ToLower(prompt[1])
					cfg.Flag = &flag
				} else {
					cfg.Flag = nil
					fmt.Println("Missing parameter")
					continue
				}
			}
			command.callback(cfg)
			cfg.Flag = nil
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

func httpGetWithCache(urlToUse string, c *config) ([]byte, error) {
	var bodyByte []byte
	var ok bool
	if bodyByte, ok = c.ReplCache.Get(urlToUse); ok {
		log.Println("data present in cache")
	} else {
		log.Println("data absent from cache")
		res, err := http.Get(urlToUse)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode == 404 {
			fmt.Println("Not Found")
			return nil, fmt.Errorf("Not found")
		}
		bodyByte, err = io.ReadAll(res.Body)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		c.ReplCache.Add(urlToUse, bodyByte)
	}
	return bodyByte, nil
}
func mapMove(c *config) error {
	var result MapApiJson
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

	bodyByte, err := httpGetWithCache(urlToUse, c)
	err = json.Unmarshal(bodyByte, &result)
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

func commandExplore(c *config) error {
	log.Println(fmt.Sprintf("entered explore with location", *c.Flag))
	var result Encounters
	urlToUse := mapAPI + *c.Flag
	bodyByte, err := httpGetWithCache(urlToUse, c)
	// log.Println(bodyByte)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bodyByte, &result)
	if err != nil {
		return err
	}
	for _, v := range result.PokemonEncounters {
		fmt.Println(v.Pokemon.Name)
	}
	return err
}

func commandCatch(c *config) error {
	var result PokemonJson
	urlToUse := pokeAPI + *c.Flag
	bodyByte, err := httpGetWithCache(urlToUse, c)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bodyByte, &result)
	if err != nil {
		return err
	}
	fmt.Println(fmt.Sprintf("Throwing a Pokeball at %s...", *c.Flag))
	chanceToCapture := (100.0 - (0.2 * float64(result.BaseExperience)))
	if rand.Intn(100) < int(chanceToCapture) {
		fmt.Println(fmt.Sprintf("%s was caught!", *c.Flag))
		c.Pokedex[*c.Flag] = result
	} else {
		fmt.Println(fmt.Sprintf("%s escaped!", *c.Flag))
	}
	return err
}

func commandInspect(c *config) error {
	if _, ok := c.Pokedex[*c.Flag]; ok {
		fmt.Println(fmt.Sprintf("ID : %d", c.Pokedex[*c.Flag].ID))
		fmt.Println(fmt.Sprintf("Name : %s", c.Pokedex[*c.Flag].Name))
		fmt.Println("Stats :")
		for i, _ := range c.Pokedex[*c.Flag].Stats {
			fmt.Println(fmt.Sprintf("	%s", c.Pokedex[*c.Flag].Stats[i].Stat.Name))
		}
		fmt.Println("Type :")
		for i, _ := range c.Pokedex[*c.Flag].Types {
			fmt.Println(fmt.Sprintf("	%s", c.Pokedex[*c.Flag].Types[i].Type.Name))
		}
	} else {
		fmt.Println(fmt.Sprintf("%s has never been captured", *c.Flag))
	}
	return nil
}

func commandPokedex(c *config) error {
	fmt.Println("Your Pokedex:")
	for _, v := range c.Pokedex {
		fmt.Println(fmt.Sprintf("- %s", v.Name))
	}
	return nil
}
