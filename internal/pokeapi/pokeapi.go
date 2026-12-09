package pokeapi

import (
  "encoding/json"
  "fmt"
  "io"
  "net/http"
)

type pokeResponse struct {
  Count     int               `json:"count"`
  Next      string            `json:"next"`
  Previous  any               `json:"previous"`
  Results   []struct {
    Name  string              `json:"name"`
    Url   string              `json:"url"`
  }                           `json:"results"`
}

type LocationList struct {
  Next      string
  Prev      string
  Locations []string
}

func GetLocations(url string) (LocationList, error) {
  res, err := http.Get(url)
  if err != nil {
    return LocationList{}, fmt.Errorf("error creating request: %w", err) 
  }

  defer res.Body.Close()

  body, err := io.ReadAll(res.Body)
  if res.StatusCode > 299 {
    return LocationList{}, fmt.Errorf("Response failed with status code: %d and body: %s\n", res.StatusCode, body)
  }
  if err != nil {
    return LocationList{}, err
  }

  var pokeRes pokeResponse

  if err := json.Unmarshal(body, &pokeRes); err != nil {
    return LocationList{}, err
  }

  pokeLs := LocationList{
    Next: pokeRes.Next,
    Prev: "",
  }
  if p, ok := pokeRes.Previous.(string); ok {
    pokeLs.Prev = p
  }

  var locs []string
  for _, l := range pokeRes.Results {
    locs = append(locs, l.Name)
  }
  pokeLs.Locations = locs

  return pokeLs, nil
}
