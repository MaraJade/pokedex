package main

import (
  "bufio"
  "fmt"
  "os"
  "strings"
)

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

func startRepl(cfg *config) {
  scanner := bufio.NewScanner(os.Stdin)

  for {
    fmt.Print("Pokedex > ")
    scanner.Scan()
    input := cleanInput(scanner.Text())
    if len(input) > 0 {
      //fmt.Println("Your command was: " + input[0])
      if value, ok := cfg.commandRegistry[input[0]]; !ok {
        fmt.Println("Unknown command")
      } else {
        args := []string{}
        if len(input) > 1 {
          args = input[1:]
        }
        err := value.callback(cfg, args...)
        if err != nil {
          fmt.Printf("error running %s: %v\n", value.name, err)
        }
      }
    }
  }
}
