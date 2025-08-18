package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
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

func fetchData(url string, target interface{}) error {
	if data, found := cache.Get(url); found {
		return json.Unmarshal(data, target)
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(bodyBytes, target); err != nil {
		return err
	}

	cache.Add(url, bodyBytes)
	return nil
}

func commandExplore(cfg *config) error {
	if cfg.LocationName == "" {
		fmt.Println("Please provide a location name")
		return nil
	}

	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", cfg.LocationName)
	var data LocationPokemonResponse
	if err := fetchData(url, &data); err != nil {
		return err
	}

	for _, p := range data.PokemonEncounters {
		fmt.Println(p.Pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *config) error {
	if cfg.LocationName == "" {
		fmt.Println("Please provide a Pokémon name")
		return nil
	}

	pokemonName := cfg.LocationName
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName)

	var pkm Pokemon
	if err := fetchData(url, &pkm); err != nil {
		fmt.Println("Could not find that Pokémon!")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pkm.Name)
	rand.Seed(time.Now().UnixNano())
	catchChance := rand.Intn(pkm.BaseExperience + 50)

	if catchChance < pkm.BaseExperience {
		fmt.Printf("%s escaped!\n", pkm.Name)
		return nil
	}

	if cfg.Pokedex == nil {
		cfg.Pokedex = make(map[string]Pokemon)
	}
	cfg.Pokedex[pkm.Name] = pkm

	fmt.Printf("%s was caught!\n", pkm.Name)
	return nil
}

func commandInspect(cfg *config) error {
    if cfg.LocationName == "" {
        fmt.Println("Please provide a Pokémon name")
        return nil
    }

    pokemonName := cfg.LocationName
    pkm, exists := cfg.Pokedex[pokemonName]
    if !exists {
        fmt.Println("you have not caught that pokemon")
        return nil
    }

    fmt.Printf("Name: %s\n", pkm.Name)
    fmt.Printf("Height: %d\n", pkm.Height)
    fmt.Printf("Weight: %d\n", pkm.Weight)

    fmt.Println("Stats:")
    for _, s := range pkm.Stats {
        fmt.Printf("  - %s: %d\n", s.Stat.Name, s.BaseStat)
    }

    fmt.Println("Types:")
    for _, t := range pkm.Types {
        fmt.Printf("  - %s\n", t.Type.Name)
    }

    return nil
}

func commandPokedex(cfg *config) error {
	if len(cfg.Pokedex) == 0 {
        fmt.Println("Your Pokedex is empty. Go catch some Pokémon!")
        return nil
    }

    fmt.Println("Your Pokedex:")
    for name := range cfg.Pokedex {
        fmt.Printf(" - %s\n", name)
    }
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
		"explore": {
			name:        "explore",
			description: "Displays pokemons at the chosen location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Displays if a pokemon is caught yet",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Displays specs of pokemon if caught ever",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays all the names of pokemon caught",
			callback:    commandPokedex,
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
		if !found {
			fmt.Println("Unknown Command")
			continue
		}

		if (cmdName == "explore" || cmdName == "catch") && len(words) > 1 {
			cfg.LocationName = words[1]
		}

		if err := cmd.callback(cfg); err != nil {
			fmt.Println("Error:", err)
		}
	}
}