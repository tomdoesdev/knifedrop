package main

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

func TestLastWords(t *testing.T) {
	stack := strings.Repeat("\nmain.go:1", 40)
	for text, want := range map[string]string{
		"":                                  "nothing",
		"one\ntwo\n":                        "one\ntwo",
		"1\n2\n3\n4\n5\n6":                  "2\n3\n4\n5\n6",
		"hello\npanic: no such die" + stack: "panic: no such die" + strings.Repeat("\nmain.go:1", 4),
	} {
		check.ErrorIf(t, last(text) != want, "%q", last(text))
	}
}
