package main

type cliCommand struct {
  name            string
  description     string
  callback        func(*config, ...string) error
}

type config struct {
  commandRegistry map[string]cliCommand
  mapNext         string
  mapPrev         string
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
    },
    mapNext: "",
    mapPrev: "",
  }
  startRepl(&cfg)
}
