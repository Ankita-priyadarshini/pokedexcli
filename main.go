package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Ankita-priyadarshini/pokedexcli/internal/pokecache"
)

var cache = pokecache.NewCache(5 * time.Second)

func cleanInput(text string) []string{
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func commandExit(cfg *config) error{
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error{
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range commands{
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func fetchLocationDetails(url string) (*LocationAreaResponse, error){
	if data, found := cache.Get(url); found {
		var st LocationAreaResponse
		if err := json.Unmarshal(data, &st); err != nil {
			return nil, err
		}
		return &st, nil
	}

	res, err := http.Get(url)
	if err != nil{
		return nil, err
	}

	defer res.Body.Close()

	bodyBytes, err := io.ReadAll(res.Body)
    if err != nil {
        return nil, err
    }

    var st LocationAreaResponse
    if err := json.Unmarshal(bodyBytes, &st); err != nil {
        return nil, err
    }

    cache.Add(url, bodyBytes)

    return &st, nil
}

func commandMap(cfg *config) error{
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.Next != nil{
		url = *cfg.Next
	}

	data, err := fetchLocationDetails(url)
	if err != nil{
		return err
	}

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	cfg.Next = data.Next
    cfg.Previous = data.Previous
    return nil
}

func commandMapb(cfg *config) error{
	if cfg.Previous == nil{
		fmt.Println("You are on the first page")
		return nil
	}

	data, err := fetchLocationDetails(*cfg.Previous)
	if err != nil{
		return err
	}

	for _, loc := range data.Results {
        fmt.Println(loc.Name)
    }

    cfg.Next = data.Next
    cfg.Previous = data.Previous
    return nil
}

func init() {
	commands = map[string]cliCommand{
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
			name:         "map",
			description:  "Displays next 20 locations",
			callback:     commandMap,
		},
		"mapb": {
			name:         "mapb",
			description:  "Displays previous 20 locations",
			callback:     commandMapb,
		},
	}
}

func main(){
	scanner := bufio.NewScanner(os.Stdin)
	cfg := &config{}

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan(){
			break
		}

		words := cleanInput(scanner.Text())

        cmdName := words[0]
		cmd, found := commands[cmdName]
		if !found{
			fmt.Println("Unknown Command")
			continue
		}

		if err := cmd.callback(cfg); err != nil {
            fmt.Println("Error:", err)
        }
	}
}