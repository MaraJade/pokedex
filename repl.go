package main

import (
  "strings"
  "os"
  "bufio"
  "fmt"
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

func startRepl() {
  scanner := bufio.NewScanner(os.Stdin)

  for {
    fmt.Print("Pokedex > ")
    scanner.Scan()
    input := cleanInput(scanner.Text())
    if len(input) > 0 {
      fmt.Println("Your command was: " + input[0])
      
    }
  }
}
