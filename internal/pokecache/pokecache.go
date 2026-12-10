package pokecache

type Cache struct {
  Data map[string][]byte
}

func NewCache() Cache {
  return Cache{
    Data: map[string][]byte{},
  }
}

func (c Cache) Add(key string, val []byte) {
  c.Data[key] = val
}

func (c Cache) Get(key string) ([]byte, bool) {
  value, ok := c.Data[key]
  if !ok {
    return nil, false
  }
  return value, true
}
