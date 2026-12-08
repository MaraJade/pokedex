package main

import (
  "strings"
  "os"
  "bufio"
  "fmt"
)

type cliCommand struct {
  name            string
  description     string
  callback func() error
}

var commandRegistry map[string]cliCommand

// Assign within init to prevent a cycle with commandHelp
func init() {
  commandRegistry = map[string]cliCommand{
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
  }
}

func cleanInput(text string) []string {
  split := strings.Split(strings.ToLower(text), " ")
  cleaned := []string{}
  for _, s := range split {
    if len(s) > 0 {
      cleaned = append(cleaned, s)
    }
  }
  return cleaned 
}

func startRepl() {
  scanner := bufio.NewScanner(os.Stdin)

  for {
    fmt.Print("Pokedex > ")
    scanner.Scan()
    input := cleanInput(scanner.Text())
    if len(input) > 0 {
      //fmt.Println("Your command was: " + input[0])
      if value, ok := commandRegistry[input[0]]; !ok {
        fmt.Println("Unknown command")
      } else {
        value.callback()
      }
    }
  }
}
