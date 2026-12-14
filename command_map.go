package main

import (
  "fmt"
  "github.com/marajade/pokedex/internal/pokeapi"
)

func commandMap(cfg *config, args ...string) error {
  url := "https://pokeapi.co/api/v2/location-area/"
  // If there's a next url, we've already called this function, so call the
  // next list
  if len(cfg.mapNext) > 0 {
    url = cfg.mapNext
  }
  locList, err := pokeapi.GetLocationArea(url)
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
