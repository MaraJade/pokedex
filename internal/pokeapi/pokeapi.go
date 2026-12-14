package pokeapi

import (
  "encoding/json"
  "fmt"
  "github.com/marajade/pokedex/internal/pokecache"
  "io"
  "net/http"
  "time"
)

type LocationList struct {
  Next      string
  Prev      string
  Locations map[string]string
}

// JSON for get list location areas endpoint
type listLocationAreaResponse struct {
  Count     int               `json:"count"`
  Next      string            `json:"next"`
  Previous  any               `json:"previous"`
  Results   []struct {
    Name  string              `json:"name"`
    Url   string              `json:"url"`
  }                           `json:"results"`
}

// JSON for get location area endpoint
type locationAreaResponse struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string             `json:"name"`
			URL  string             `json:"url"`
		}                         `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int             `json:"rate"`
			Version struct {
				Name string           `json:"name"`
				URL  string           `json:"url"`
			}                       `json:"version"`
		}                         `json:"version_details"`
	}                           `json:"encounter_method_rates"`
	Location struct {
		Name string               `json:"name"`
		URL  string               `json:"url"`
	}                           `json:"location"`
	Names []struct {
		Name     string           `json:"name"`
		Language struct {
			Name string             `json:"name"`
			URL  string             `json:"url"`
		}                         `json:"language"`
	}                           `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string             `json:"name"`
			URL  string             `json:"url"`
		}                         `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string           `json:"name"`
				URL  string           `json:"url"`
			}                       `json:"version"`
			MaxChance        int    `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel int          `json:"min_level"`
				MaxLevel int          `json:"max_level"`
				Chance   int          `json:"chance"`
				Method   struct {
					Name string         `json:"name"`
					URL  string         `json:"url"`
				}                     `json:"method"`
				ConditionValues []any `json:"condition_values"`
				PokemonDetails  any   `json:"pokemon_details"`
			}                       `json:"encounter_details"`
		}                         `json:"version_details"`
	}                           `json:"pokemon_encounters"`
}

// I don't like globals but this is the simplest way to do it
var cache = pokecache.NewCache(time.Minute * 5)

func GetLocationArea(url string) (LocationList, error) {
  // Check the cache first
  body, cached := cache.Get(url)
  if !cached {
    res, err := http.Get(url)
    if err != nil {
      return LocationList{}, fmt.Errorf("error creating request: %w", err) 
    }

    defer res.Body.Close()

    body, err = io.ReadAll(res.Body)
    if res.StatusCode > 299 {
      return LocationList{}, fmt.Errorf("response failed with status code: %d and body: %s\n", res.StatusCode, body)
    }
    if err != nil {
      return LocationList{}, err
    }
  }

  var pokeRes listLocationAreaResponse
  if err := json.Unmarshal(body, &pokeRes); err != nil {
    return LocationList{}, err
  }

  // Don't cache until after the body has been successfully unmarshalled 
  // Re-caching to reset the timer
  cache.Add(url, body)

  pokeLs := LocationList{
    Next: pokeRes.Next,
    Prev: "",
    Locations: map[string]string{},
  }
  if p, ok := pokeRes.Previous.(string); ok {
    pokeLs.Prev = p
  }

  //var locs []string
  for _, l := range pokeRes.Results {
    pokeLs.Locations[l.Name] = l.Url
    //locs = append(locs, l.Name)
  }
  //pokeLs.Locations = locs

  return pokeLs, nil
}

func GetArea(areaName string) ([]string, error) {
  locs, err := GetLocationArea("https://pokeapi.co/api/v2/location-area/")
  if err != nil {
    return []string{}, err
  }
  url, ok := locs.Locations[areaName]
  for !ok {
    locs, err = GetLocationArea("https://pokeapi.co/api/v2/location-area/")
    if err != nil {
      return []string{}, err
    }
    url, ok = locs.Locations[areaName]
  }

  //url := "https://pokeapi.co/api/v2/location-area/" + areaID
  body, cached := cache.Get(url)
  if !cached {
    res, err := http.Get(url)
    if err != nil {
      return []string{}, fmt.Errorf("error creating request: %w", err) 
    }

    defer res.Body.Close()

    body, err = io.ReadAll(res.Body)
    if res.StatusCode > 299 {
      return []string{}, fmt.Errorf("response failed with status code: %d and body: %s\n", res.StatusCode, body)
    }
    if err != nil {
      return []string{}, err
    }
  }

  var areaInfo locationAreaResponse
  if err := json.Unmarshal(body, &areaInfo); err != nil {
    return []string{}, err
  }

  cache.Add(url, body)

  var pokemon []string
  for _, p := range areaInfo.PokemonEncounters {
    pokemon = append(pokemon, p.Pokemon.Name)
  }

  return pokemon, nil
}
