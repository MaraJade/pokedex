package main

import (
  "fmt"
  "github.com/marajade/pokedex/internal/pokeapi"
)

func commandExplore(cfg *config, args ...string) error {
  areaName := args[0]
  fmt.Println("Exploring " + areaName + "...")

  pokemon, err := pokeapi.GetArea(areaName)
  if err != nil {
    return err
  }

  fmt.Println("Found Pokemon:")

  for _, p := range pokemon {
    fmt.Printf(" - %s\n", p)
  }

  return nil
}
