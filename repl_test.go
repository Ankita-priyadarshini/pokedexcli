package main

import (
    "testing"
)

func TestCleanInput(t *testing.T) {
    cases := []struct {
        input    string
        expected []string
    }{
        {
            input:    "  hello  world  ",
            expected: []string{"hello", "world"},
        },
        {
            input:    "Go   Lang",
            expected: []string{"go", "lang"},
        },
        {
            input:    "  Mixed   CASE   Words ",
            expected: []string{"mixed", "case", "words"},
        },
    }

    for _, c := range cases {
        actual := cleanInput(c.input)

        if len(actual) != len(c.expected) {
            t.Errorf("Length mismatch for input %q: got %d, expected %d",
                c.input, len(actual), len(c.expected))
        }

        for i := range actual {
            if actual[i] != c.expected[i] {
                t.Errorf("Mismatch at index %d for input %q: got %q, expected %q",
                    i, c.input, actual[i], c.expected[i])
            }
        }
    }
}
