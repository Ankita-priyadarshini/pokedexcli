package main

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
    Next     *string
    Previous *string
}

type LocationArea struct {
    Name string `json:"name"`
}

type LocationAreaResponse struct {
    Count    int             `json:"count"`
    Next     *string         `json:"next"`
    Previous *string         `json:"previous"`
    Results  []LocationArea  `json:"results"`
}

var commands map[string]cliCommand