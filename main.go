package main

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
    },
  }
  startRepl(&cfg)
}
