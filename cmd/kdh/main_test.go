package main

import (
	"os"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

func TestRefusesFlagsThatDoNothing(t *testing.T) {
	for args, why := range map[string]string{
		"-new":                    "needs -log",
		"-window":                 "needs -log",
		"-log try -fast":          "needs -window",
		"-log try -seed 8":        "already says",
		"-log try -lua {}":        "already says",
		"-replay try -seed 8":     "doesn’t go with",
		"-save x.json -seed 8":    "already says",
		"-log try -save x.json":   "already says",
		"-seed 8 some.jsonl":      "leave out the flags",
		"-lua {} -lua-file x.lua": "not both",
	} {
		_, err := parse(strings.Fields(args))
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), why), "%s: %v", args, err)
	}
	for _, name := range []string{"-save", "-replay", "-log", "-lua-file"} {
		_, err := parse([]string{name, ""})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "is empty"), "%s: %v", name, err)
	}
	_, err := parse(strings.Fields("-pack test -seed 8 -new -log try"))
	check.NoError(t, err)
}

// Waiting for moves that never come would stop whoever started it.
func TestOnlyWaitsForAPipe(t *testing.T) {
	r, w, err := os.Pipe()
	check.NoError(t, err)
	go func() { _, _ = w.WriteString("moves"); _ = w.Close() }()
	got, err := piped(r)
	check.ErrorIf(t, err != nil || string(got) != "moves", "%q, %v", got, err)
	null, err := os.Open(os.DevNull)
	check.NoError(t, err)
	got, err = piped(null)
	check.ErrorIf(t, err != nil || got != nil, "%q, %v", got, err)
}
