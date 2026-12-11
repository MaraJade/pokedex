package pokecache

import (
  "sync"
  "time"
)

type cacheEntry struct {
  createdAt time.Time
  val       []byte
}

type Cache struct {
  Data  map[string]cacheEntry
  mu    *sync.Mutex
}

func NewCache(interval time.Duration) Cache {
  c := Cache{
    Data: map[string]cacheEntry{},
    mu: &sync.Mutex{},
  }
  go c.reapLoop(interval)
  return c
}

func (c Cache) Add(key string, val []byte) {
  c.mu.Lock()
  defer c.mu.Unlock()
  c.Data[key] = cacheEntry{
    val: val,
    createdAt: time.Now(),
  }
}

func (c Cache) Get(key string) ([]byte, bool) {
  c.mu.Lock()
  defer c.mu.Unlock()
  value, ok := c.Data[key]
  if !ok {
    return nil, false
  }
  return value.val, true
}

func (c Cache) reapLoop(interval time.Duration) {
  ticker := time.NewTicker(time.Second)
  defer ticker.Stop()
  for range ticker.C {
    c.mu.Lock()
    for key, value := range c.Data {
      if time.Since(value.createdAt) > interval {
        delete(c.Data, key)
      }
    }
    // Manual unlock, defer doesn't work
    // Probably due to the function not returning or something
    c.mu.Unlock()
  }
}
