package main

import (
  "fmt"
  "github.com/marajade/pokedex/internal/pokeapi"
)

func commandMap(cfg *config) error {
  url := "https://pokeapi.co/api/v2/location-area/"
  // If there's a next url, we've already called this function, so call the
  // next list
  if len(cfg.mapNext) > 0 {
    url = cfg.mapNext
  }
  locList, err := pokeapi.GetLocations(url)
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
