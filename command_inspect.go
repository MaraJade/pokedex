package main

import (
  "fmt"
)

func commandInspect(cfg *config, args ...string) error {
  pokemon := args[0]

  pokeInfo, ok := cfg.pokedex[pokemon]
  if !ok {
    fmt.Println("You have not caught that pokemon")
    return nil
  }

  fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n", pokeInfo.Name, pokeInfo.Height, pokeInfo.Weight)
  fmt.Printf("Stats:\n")
  fmt.Printf(" -hp: %d\n -attack: %d\n", pokeInfo.Stats.HP, pokeInfo.Stats.Attack)
  fmt.Printf(" -defense: %d\n -special-attack: %d\n", pokeInfo.Stats.Defense, pokeInfo.Stats.SpecialAttack)
  fmt.Printf(" -special-defense: %d\n -speed: %d\n", pokeInfo.Stats.SpecialDefense, pokeInfo.Stats.Speed)
  fmt.Printf("Types:\n")

  for _, t := range pokeInfo.Types {
    fmt.Printf(" - %s\n", t)
  }

  return nil
}
