package main

import (
	"fmt"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// This deal reaches the Keeper without depending on a random bot to win a fight.
const stackFixture = `{"run":{"seed":11,"class":"pugilist","adventurer":"marta","health":35,"threat":98,"delve":{"id":"crown","stacks":[["merchant","quiet_corner"],["rats"],["chest"]]}}}`

func stackSession(t *testing.T, cat *sim.Catalog) *session.Session {
	t.Helper()
	s, err := session.Replay(cat, t.TempDir(), "table", strings.NewReader(stackFixture))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

// Go through the typed parser, canonical recording spelling and real play
// loop with each new kind. Plain numbers work, recordings also pin the copy.
func typeStackMoves(t *testing.T, cat *sim.Catalog, tried map[sim.CommandKind]int) {
	t.Helper()
	s := stackSession(t, cat)
	for _, word := range []string{"pass 3", "use 1", "leave", "tool lantern 1", "tool hook 1", "use 1", "keeper"} {
		l, err := read(word)
		if err != nil {
			t.Fatal(err)
		}
		c, err := s.Resolve(l)
		if err != nil {
			t.Fatalf("%s: %v", word, err)
		}
		typeIt(t, s, c)
		tried[c.Kind]++
	}
}

// A visible action always has a terminal equivalent. Check only public data,
// including valid target lists and cards remembered underneath the tops.
func stacksShown(v *player.Stacks) (want []string) {
	for i, p := range v.Piles {
		want = append(want, pileShown(i+1, p)...)
	}
	for _, tool := range v.Tools {
		want = append(want, tool.Name, tool.Text)
	}
	return want
}

func pileShown(n int, p player.Stack) (want []string) {
	if p.Use != nil {
		want = append(want, fmt.Sprintf("use %d", n), p.Top.Name, p.Top.Warning)
	}
	if p.Pass != nil {
		want = append(want, fmt.Sprintf("pass %d", n))
	}
	if p.Below != nil {
		want = append(want, p.Below.Name)
	}
	return want
}

func TestStackTable(t *testing.T) {
	s := stackSession(t, testCatalog(t))
	opening := typed(t, s, "look")
	shows(t, opening, "use 2", "pass 1", "tool hook", "tool lantern", "Keeper after purchase", "0/6 wins")
	for _, hidden := range []string{"Quiet Corner", "pass 2", "STAIRS", "grid 1"} {
		if strings.Contains(opening, hidden) {
			t.Errorf("opening included %q\n%s", hidden, opening)
		}
	}
	shows(t, typed(t, s, "tool lantern 1"), "Remembered below", "Quiet Corner", "0/1 uses")
	shows(t, typed(t, s, "tool hook 1"), "Remembered below", "Merchant", "Quiet Corner")
	shows(t, typed(t, s, "use 1"), "Threat 100", "Keeper", "keeper", "Fight")
}

func TestStackWords(t *testing.T) {
	for text, want := range map[string]string{
		"use 1":           `{"stack":1}`,
		"pass 3#22":       `{"pass":3,"source":22}`,
		"tool new item 2": `{"tool":"new_item","stack":2}`,
		"tool other 1#4":  `{"tool":"other","stack":1,"source":4}`,
		"keeper":          `{"keeper":true}`,
		"leave":           `{"leave":true}`,
	} {
		checkReading(t, text, want)
	}
	for _, text := range []string{"tool 1", "pass 0", "pass 4", "use 2 extra", "use 1#0", "tool a -1", "leave 1"} {
		if _, err := read(text); err == nil {
			t.Errorf("invalid input accepted: %s", text)
		}
	}
}

// Keep testing the legacy terminal renderer with a full explicit grid.
func TestLegacyScreenShowsChoices(t *testing.T) {
	cat := testCatalog(t)
	for seed := range uint64(12) {
		setup, err := headless.Choice{Adventurer: "debug_pip"}.Setup(cat, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := sim.TheBoard()
		setup.Delve.Shape = &b
		s, err := session.New(cat, t.TempDir(), setup)
		if err != nil {
			t.Fatal(err)
		}
		checkScreens(t, s, seed)
	}
}
