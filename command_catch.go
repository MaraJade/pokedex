package main

import (
  "fmt"
  "github.com/marajade/pokedex/internal/pokeapi"
  "math/rand"
)

func commandCatch(cfg *config, args ...string) error {
  pokemon := args[0]
  fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)

  pokeInfo, err := pokeapi.GetPokemon(pokemon)
  if err != nil {
    return err
  }

  chance := rand.Intn(pokeInfo.BaseExperience)
  // There is a better way to do this but I can't think of it for some reason
  if chance <= 20 {
    fmt.Printf("%s was caught!\n", pokemon)
    cfg.pokedex[pokemon] = pokeInfo
  } else {
    fmt.Printf("%s escaped!\n", pokemon)
  }

  return nil
}
