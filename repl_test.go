package main

import (
  "testing"
  "reflect"
)

func TestCleanInput(t *testing.T) {
  cases := []struct {
    input     string
    expected  []string
  }{
    {
      input: "  hello  world  ",
      expected: []string{"hello", "world"},
    },
    {
      input: "Charmander Bulbasaur PIKACHU",
      expected: []string{"charmander", "bulbasaur", "pikachu"},
    },
    {
      input: "OneWord",
      expected: []string{"oneword"},
    },
    {
      input: "May the Force be with you!",
      expected: []string{"may", "the", "force", "be", "with", "you!"},
    },
    {
      input: "Spaa aaaa      a  aa ce",
      expected: []string{"spaa", "aaaa", "a", "aa", "ce"},
    },
  }

  for _, c := range cases {
    actual := cleanInput(c.input)
    // Check the length of the actual slice
    // if they don't match, use t.Errorf and continue to the next case
    if len(actual) != len(c.expected) {
      // error and continue here
      t.Errorf("expected length: %d, got: %d", len(c.expected), len(actual))
      continue
    }
    for i := range actual {
      word := actual[i]
      expectedWord := c.expected[i]
      // Check each word in the slice
      // if they don't match, use t.Errorf to print an error message
      // and fail the test
      if !reflect.DeepEqual(word, expectedWord) {
        t.Errorf("expected: %s, got: %s", expectedWord, word)
      }
    }
  }
}
