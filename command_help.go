package main

import (
  "fmt"
)

func commandHelp() error {
  fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
  for _, command := range commandRegistry {
    fmt.Printf("%s: %s\n", command.name, command.description)
  }
  return nil
}
