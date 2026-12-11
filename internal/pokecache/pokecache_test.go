package pokecache

import (
  "fmt"
  "testing"
  "time"
  "reflect"
)

func TestPokecache(t *testing.T) {
  cases := []struct {
    key           string
    val           []byte
    expectedBool  bool
  }{
    {
      key: "test",
      val: []byte(`test`),
      expectedBool: true,
    },
    {
      key: "bananas",
      val: []byte(`fish`),
      expectedBool: true,
    },
    {
      key: "test",
      val: []byte(`replaced test`),
      expectedBool: true,
    },
    {
      key: "fish",
      val: []byte(`bananas`),
      expectedBool: true,
    },
    {
      key: "test",
      val: []byte(`re-replace test`),
      expectedBool: true,
    },
  }

  // There's probably a better way to do this involving checking if a struct
  // field is empty but I'm just gonna keep it simple for now
  emptyCases := []string{"emptyTest", "anotherEmptyTest"}

  interval := time.Second * 5
  checkInterval := time.Second * 6
  cache := NewCache(interval)
  for _, c := range cases {
    cache.Add(c.key, c.val)
    actualByte, actualBool := cache.Get(c.key)
    if !reflect.DeepEqual(c.val, actualByte) {
      t.Errorf("expected %v, got: %v", c.val, actualByte)
    }
    if c.expectedBool != actualBool {
      t.Errorf("expected %t, got: %t", c.expectedBool, actualBool)
    }
  }

  for _, e := range emptyCases {
    actualByte, actualBool := cache.Get(e)
    if actualByte != nil {
      t.Errorf("expected nil, got: %v", actualByte)
    }
    if actualBool {
      t.Errorf("expected false, got: %t", actualBool)
    }
  }

  fmt.Println("Sleeping to test cache clearance")
  time.Sleep(checkInterval)
  fmt.Println("Waking")
  for _, c := range cases {
    if time.Since(cache.Data[c.key].createdAt) > checkInterval {
      actualByte, actualBool := cache.Get(c.key)
      if actualByte != nil {
        t.Errorf("expected nil, got: %v", actualByte)
      }
      if actualBool {
        t.Errorf("expected false, got: %t", actualBool)
      }
    }
  }
}
