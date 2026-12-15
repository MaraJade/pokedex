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

type PokeStats struct {
  HP              int
  Attack          int
  Defense         int
  SpecialAttack   int
  SpecialDefense  int
  Speed           int
}

type Pokemon struct {
  Name            string
  Url             string
  Height          int
  Weight          int
  BaseExperience  int
  Stats           PokeStats
  Types           []string
}

// JSON for various list endpoints
// e.g. List locations, list pal park areas, list pokemon, etc.
type listResponse struct {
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

// JSON for get pokemon endpoint
type pokemonResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Abilities      []struct {
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
	} `json:"abilities"`
	PastAbilities []struct {
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
		Abilities []struct {
			IsHidden bool `json:"is_hidden"`
			Slot     int  `json:"slot"`
			Ability  any  `json:"ability"`
		} `json:"abilities"`
	} `json:"past_abilities"`
	Forms []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"forms"`
	GameIndices []struct {
		GameIndex int `json:"game_index"`
		Version   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"version"`
	} `json:"game_indices"`
	HeldItems              []any  `json:"held_items"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves                  []struct {
		Move struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt int `json:"level_learned_at"`
			VersionGroup   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version_group"`
			MoveLearnMethod struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"move_learn_method"`
			Order            any `json:"order"`
			EnhancementLevel any `json:"enhancement_level"`
		} `json:"version_group_details"`
	} `json:"moves"`
	Species struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"species"`
	Sprites struct {
		Other struct {
			Home struct {
				FrontShiny       string `json:"front_shiny"`
				FrontFemale      any    `json:"front_female"`
				FrontDefault     string `json:"front_default"`
				FrontShinyFemale any    `json:"front_shiny_female"`
			} `json:"home"`
			Showdown struct {
				BackShiny        string `json:"back_shiny"`
				BackFemale       any    `json:"back_female"`
				FrontShiny       string `json:"front_shiny"`
				BackDefault      string `json:"back_default"`
				FrontFemale      any    `json:"front_female"`
				FrontDefault     string `json:"front_default"`
				BackShinyFemale  any    `json:"back_shiny_female"`
				FrontShinyFemale any    `json:"front_shiny_female"`
			} `json:"showdown"`
		} `json:"other"`
		Versions struct {
			GenerationI struct {
				Yellow struct {
					BackGbc              string `json:"back_gbc"`
					BackGray             string `json:"back_gray"`
					FrontGbc             string `json:"front_gbc"`
					FrontGray            string `json:"front_gray"`
					BackDefault          string `json:"back_default"`
					FrontDefault         string `json:"front_default"`
					BackTransparent      string `json:"back_transparent"`
					FrontTransparent     string `json:"front_transparent"`
					BackTransparentGray  string `json:"back_transparent_gray"`
					FrontTransparentGray string `json:"front_transparent_gray"`
				} `json:"yellow"`
				RedBlue struct {
					BackGray             string `json:"back_gray"`
					FrontGray            string `json:"front_gray"`
					BackDefault          string `json:"back_default"`
					FrontDefault         string `json:"front_default"`
					BackTransparent      string `json:"back_transparent"`
					FrontTransparent     string `json:"front_transparent"`
					BackTransparentGray  string `json:"back_transparent_gray"`
					FrontTransparentGray string `json:"front_transparent_gray"`
				} `json:"red-blue"`
			} `json:"generation-i"`
			GenerationV struct {
				Icons struct {
					Animated struct {
						FrontDefault string `json:"front_default"`
					} `json:"animated"`
					FrontDefault string `json:"front_default"`
				} `json:"icons"`
				BlackWhite struct {
					Animated struct {
						BackShiny        string `json:"back_shiny"`
						BackFemale       any    `json:"back_female"`
						FrontShiny       string `json:"front_shiny"`
						BackDefault      string `json:"back_default"`
						FrontFemale      any    `json:"front_female"`
						FrontDefault     string `json:"front_default"`
						BackShinyFemale  any    `json:"back_shiny_female"`
						FrontShinyFemale any    `json:"front_shiny_female"`
					} `json:"animated"`
					BackShiny        string `json:"back_shiny"`
					BackFemale       any    `json:"back_female"`
					FrontShiny       string `json:"front_shiny"`
					BackDefault      string `json:"back_default"`
					FrontFemale      any    `json:"front_female"`
					FrontDefault     string `json:"front_default"`
					BackShinyFemale  any    `json:"back_shiny_female"`
					FrontShinyFemale any    `json:"front_shiny_female"`
				} `json:"black-white"`
			} `json:"generation-v"`
		} `json:"versions"`
		BackShiny        string `json:"back_shiny"`
		BackFemale       any    `json:"back_female"`
		FrontShiny       string `json:"front_shiny"`
		BackDefault      string `json:"back_default"`
		FrontFemale      any    `json:"front_female"`
		FrontDefault     string `json:"front_default"`
		BackShinyFemale  any    `json:"back_shiny_female"`
		FrontShinyFemale any    `json:"front_shiny_female"`
	} `json:"sprites"`
	Cries struct {
		Latest string `json:"latest"`
		Legacy string `json:"legacy"`
	} `json:"cries"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	PastStats []struct {
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
		Stats []struct {
			BaseStat int `json:"base_stat"`
			Effort   int `json:"effort"`
			Stat     struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"stat"`
		} `json:"stats"`
	} `json:"past_stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	PastTypes []any `json:"past_types"`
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

  var pokeRes listResponse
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

  for _, l := range pokeRes.Results {
    pokeLs.Locations[l.Name] = l.Url
  }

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

func listPokemon(url string) (listResponse, error) {
  // Check the cache first
  body, cached := cache.Get(url)
  if !cached {
    res, err := http.Get(url)
    if err != nil {
      return listResponse{}, fmt.Errorf("error creating request: %w", err) 
    }

    defer res.Body.Close()

    body, err = io.ReadAll(res.Body)
    if res.StatusCode > 299 {
      return listResponse{}, fmt.Errorf("response failed with status code: %d and body: %s\n", res.StatusCode, body)
    }
    if err != nil {
      return listResponse{}, err
    }
  }

  var pokeList listResponse
  if err := json.Unmarshal(body, &pokeList); err != nil {
    return listResponse{}, err
  }

  // Don't cache until after the body has been successfully unmarshalled 
  // Re-caching to reset the timer
  cache.Add(url, body)

  return pokeList, nil
}

func GetPokemon(pokemon string) (Pokemon, error){
  url := "https://pokeapi.co/api/v2/pokemon/"

  pokeList, err := listPokemon(url)
  if err != nil {
    return Pokemon{}, err
  }

  var pokeURL string
  found := false
  for _, r := range pokeList.Results {
    if r.Name == pokemon {
      pokeURL = r.Url
      found = true
      break
    }
  }
  for !found {
    pokeList, err = listPokemon(pokeList.Next)
    if err != nil {
      return Pokemon{}, err
    }
    for _, r := range pokeList.Results {
      if r.Name == pokemon {
        pokeURL = r.Url
        found = true
        break
      }
    }
  }

  // Check the cache first
  body, cached := cache.Get(pokeURL)
  if !cached {
    res, err := http.Get(pokeURL)
    if err != nil {
      return Pokemon{}, fmt.Errorf("error creating request: %w", err) 
    }

    defer res.Body.Close()

    body, err = io.ReadAll(res.Body)
    if res.StatusCode > 299 {
      return Pokemon{}, fmt.Errorf("response failed with status code: %d and body: %s\n", res.StatusCode, body)
    }
    if err != nil {
      return Pokemon{}, err
    }
  }

  var pokeRes pokemonResponse 
  if err := json.Unmarshal(body, &pokeRes); err != nil {
    return Pokemon{}, err
  }

  // Don't cache until after the body has been successfully unmarshalled 
  // Re-caching to reset the timer
  cache.Add(pokeURL, body)

  stats := map[string]int{}
  for _, s := range pokeRes.Stats {
    stats[s.Stat.Name] = s.BaseStat
  }

  types := []string{}
  for _, t := range pokeRes.Types {
    types = append(types, t.Type.Name)
  }

  return Pokemon{
    Name: pokemon,
    Url: pokeURL,
    Height: pokeRes.Height,
    Weight: pokeRes.Weight,
    BaseExperience: pokeRes.BaseExperience,
    Stats: PokeStats {
      HP: stats["hp"],
      Attack: stats["attack"],
      Defense: stats["defense"],
      SpecialAttack: stats["special-attack"],
      SpecialDefense: stats["special-defense"],
      Speed: stats["speed"],
    },
    Types: types,
  }, nil
}
