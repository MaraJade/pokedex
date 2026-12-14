package main

import (
  "fmt"
  "github.com/marajade/pokedex/internal/pokeapi"
)

func commandMapb(cfg *config, args ...string) error {
  if len(cfg.mapPrev) <= 0 {
    fmt.Println("You're on the first page")
    return nil
  }
  
  locList, err := pokeapi.GetLocationArea(cfg.mapPrev)
  if err != nil {
    return err
  }

  cfg.mapNext = locList.Next
  cfg.mapPrev = locList.Prev

  for name, _ := range locList.Locations {
    fmt.Println(name)
  }
  return nil
}
