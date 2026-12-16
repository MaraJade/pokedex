package main

import (
  "github.com/marajade/pokedex/internal/pokeapi"
)

type cliCommand struct {
  name            string
  description     string
  callback        func(*config, ...string) error
}

type config struct {
  commandRegistry map[string]cliCommand
  mapNext         string
  mapPrev         string
  // Not sure this is where this should go, but it's where I'm putting it now
  pokedex         map[string]pokeapi.Pokemon
}

func main() {
  cfg := config{
    commandRegistry: map[string]cliCommand{
      "exit": {
          name:        "exit",
          description: "Exit the Pokedex",
          callback:    commandExit,
      },
      "help": {
          name:         "help",
          description:  "Displays a help message",
          callback:     commandHelp,
      },
      "map": {
        name:         "map",
        description:  "List location areas",
        callback:     commandMap,
      },
      "mapb": {
        name:         "mapb",
        description:  "List previous page of location areas",
        callback:     commandMapb,
      },
      "explore": {
        name:         "explore",
        description:  "Explore an area by name",
        callback:     commandExplore,
      },
      "catch": {
        name:         "catch",
        description:  "Attempt to catch a pokemon",
        callback:     commandCatch,
      },
      "inspect": {
        name:         "inspect",
        description:  "List information about a caught pokemon",
        callback:     commandInspect,
      },
      "pokedex": {
        name:         "pokedex",
        description:  "List the pokemon in the pokedex",
        callback:     commandPokedex,
      },
    },
    mapNext: "",
    mapPrev: "",
    pokedex: map[string]pokeapi.Pokemon{},
  }
  startRepl(&cfg)
}
