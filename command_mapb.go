package main

import (
  "fmt"
  "github.com/marajade/pokedex/internal/pokeapi"
)

func commandMapb(cfg *config) error {
  if len(cfg.mapPrev) <= 0 {
    fmt.Println("You're on the first page")
    return nil
  }
  
  locList, err := pokeapi.GetLocations(cfg.mapPrev)
  if err != nil {
    return err
  }

  cfg.mapNext = locList.Next
  cfg.mapPrev = locList.Prev

  for _, l := range locList.Locations {
    fmt.Println(l)
  }
  return nil
}
