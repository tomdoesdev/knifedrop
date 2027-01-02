package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
	"knifedrop/engine/player"
)

// Returning to the second page must keep the same copy focused, even
// if several identical cards or recipes exist on the previous page.
func TestReturnToCollection(t *testing.T) {
	var a app
	a.binds = testKeys(t)
	a.panel = "deck"
	a.view.Deck = []engine.Card{{ID: 11, Name: "Same"}, {ID: 23, Name: "Same", Upgrades: []engine.Card{{Name: "Left"}, {Name: "Right"}}}}
	a.choices = []engine.Command{{Action: "upgrade", Source: 11, Branch: 2}, {Action: "upgrade", Source: 23, Branch: 2}}
	a.click(zone{kind: "page", id: 1})
	a.area("improve", 23, 100, 100, 200, 50)
	a.focusControls(0)
	a.do(binding.Next)
	a.do(binding.Confirm)
	cmd, ok := a.branchCommand(2)
	if !ok || cmd.Source != 23 || a.inspectedCard().Upgrades[1].Name != "Right" {
		t.Fatal("wrong branch")
	}
	if len(a.zones) != 0 {
		t.Fatal("stale targets")
	}
	a.do(binding.Confirm)
	a.receive(input{keys: []ebiten.Key{ebiten.KeyEscape}})
	a.handle()
	if a.page != 1 || a.panel != "deck" || !a.highlighted("improve", 23) {
		t.Fatal("lost selection")
	}
}

// The forge compares and confirms the exact pair. A different recipe
// occupying the same list position is never an acceptable substitute.
func TestCompareMatchingIngredients(t *testing.T) {
	var a app
	a.view = engine.View{Decision: engine.Visit, Gear: []engine.Item{{ID: 4, Name: "Ring"}, {ID: 6, Name: "Ring"}, {ID: 8, Name: "Ring"}},
		Merges: []player.Merge{{Left: 4, Right: 6, Name: "Crown"}, {Left: 4, Right: 8, Name: "Crown"}}}
	a.choices = []engine.Command{{Action: "combine", Source: 4, Target: 6}, {Action: "combine", Source: 4, Target: 8}}
	a.click(zone{kind: "forge", id: 1})
	if !a.validPair() || a.pair.Target != 8 || a.mergeText("right.name") != "Ring #8" {
		t.Fatal("wrong ingredients")
	}
	a.openPanel("deck")
	a.choices[1].Number++ // moving an item in the inventory is a decision
	a.dismiss()
	if cmd, ok := a.commandFor(zone{kind: "combine"}); !ok || cmd != a.choices[1] {
		t.Fatal("modal lost pair")
	}
	a.view.Merges[1] = a.view.Merges[0]
	if a.validPair() {
		t.Fatal("substituted ingredients")
	}
	a.click(zone{kind: "combine"})
	a.click(zone{kind: "back"})
	if !a.highlighted("forge", 1) || a.validPair() {
		t.Fatal("lost recipe or kept stale payment")
	}
}

func TestInvalidCollectionReload(t *testing.T) {
	a := sandboxGame(t)
	a.layoutDemo = &layoutPreview{}
	for _, tc := range []struct{ file, from, to, reason string }{
		{"themes.lua", "heading = 54", "heading = 6", "heading"},
		{"collections.lua", "columns = 4", "columns = 7", "columns"},
		{"collections.lua", "rows = 2", "rows = 4", "rows"},
		{"collections.lua", "entry.upgrade", "entry.forget", "action"},
		{"collections.lua", "recipe.pair", "entry.card", "value"},
		{"collections.lua", "branch.choose", "second.choose", "action"},
		{"collections.lua", "branch.card", "first.card", "value"},
		{"collections.lua", "branch.card", "current.card", "value"},
		{"visits.lua", "choice.help", "unknown", "value"},
		{"visits.lua", "secondary = true", "hideunavailable = true", "hideunavailable"},
		{"visits.lua", "secondary = true", "secondary = function() end", "secondary"},
	} {
		t.Run(tc.from, func(t *testing.T) {
			files := previewFiles(t)
			file := "ui/" + tc.file
			files[file].Data = replaceFixture(t, files[file].Data, tc.from, tc.to)
			a.reloadLayouts(files)
			if !strings.Contains(a.layoutDemo.problem, file) || !strings.Contains(a.layoutDemo.problem, tc.reason) {
				t.Fatal(a.layoutDemo.problem)
			}
		})
	}
}

// Force the new confirmation to land on top of its opener, independent
// of the current skin. A redraw between clicks used to spend the upgrade.
func TestComparisonDoesNotInheritDoubleClick(t *testing.T) {
	for _, tc := range []struct {
		open, confirm string
		id            engine.ID
	}{
		{"improve", "branch", 10}, {"forge", "combine", 0},
	} {
		t.Run(tc.open, func(t *testing.T) {
			checkDoubleClick(t, tc.open, tc.confirm, tc.id)
		})
	}
}

func checkDoubleClick(t *testing.T, open, confirm string, id engine.ID) {
	t.Helper()
	var a app
	a.layoutDemo = &layoutPreview{}
	a.view.Merges = []player.Merge{{Left: 1, Right: 2}}
	a.choices = []engine.Command{{Action: "upgrade", Source: 10, Branch: 1}, {Action: "combine", Source: 1, Target: 2}}
	a.area(open, id, 0, 0, 100, 100)
	a.release(a.under(), a.under())
	if a.inspect.kind != open {
		t.Fatal("did not open comparison")
	}
	a.area(confirm, 1, 0, 0, 100, 100)
	a.now += 90
	a.in.x = 3
	a.release(a.under(), a.under())
	if a.layoutDemo.notice != "" || a.inspect.kind == "" {
		t.Fatal("second click reached confirmation")
	}
	a.now += 500
	a.release(a.under(), a.under())
	if !strings.Contains(a.layoutDemo.notice, confirm) {
		t.Fatal("later confirmation blocked")
	}
}

// Each column should identify its own branch on the exact same card copy.
// The group is also safe when the designer stacks the choices vertically.
func TestUpgradeBindings(t *testing.T) {
	for _, layout := range []string{"row", "column"} {
		files := previewFiles(t)
		file := files["ui/collections.lua"]
		file.Data = replaceFixture(t, file.Data, `layout = "row"`, `layout = "`+layout+`"`)
		sheets, err := dialog.Load(files)
		if err != nil {
			t.Fatal(err)
		}
		checkBranchCells(t, sheets["upgrade"].Compose(2))
	}
}

func checkBranchCells(t *testing.T, plan dialog.Layout) {
	t.Helper()
	var a app
	card := engine.Card{ID: 7, Upgrades: []engine.Card{{Name: "Left"}, {Name: "Right"}}}
	a.view.Deck = []engine.Card{{ID: 3}, card}
	a.choices = []engine.Command{{Action: "upgrade", Source: 7, Branch: 2}, {Action: "upgrade", Source: 7, Branch: 1}}
	a.compare(zone{kind: "improve", id: card.ID})
	var portraits, actions []string
	for _, c := range plan.Cells {
		switch {
		case c.Node.Value == "branch.card":
			portraits = append(portraits, a.boundCard(c).Name)
		case c.Node.Action == "branch.choose":
			actions = append(actions, chosenName(t, &a, c, card))
		}
	}
	if !slices.Equal(portraits, []string{"Left", "Right"}) || !slices.Equal(portraits, actions) {
		t.Fatal(portraits, actions)
	}
}

// Read back the committed choice independently of the displayed index.
func chosenName(t *testing.T, a *app, c dialog.Cell, card engine.Card) string {
	t.Helper()
	cmd, ok := a.commandFor(a.buttonTarget(c))
	if !ok || cmd.Source != card.ID {
		t.Fatal("missing or substituted upgrade")
	}
	return card.Upgrades[cmd.Branch-1].Name
}

// The guard only consumes a repeated click in place. The player can
// immediately point to another button or choose one from the keyboard.
func TestComparisonAcceptsDeliberateInput(t *testing.T) {
	var a app
	a.layoutDemo = &layoutPreview{}
	a.choices = []engine.Command{{Action: "upgrade", Source: 7, Branch: 1}}
	a.pointerClick(zone{kind: "improve", id: 7})
	a.area("branch", 1, 50, 0, 100, 100)
	a.focusControls(0)
	a.do(binding.Next)
	a.do(binding.Confirm)
	if a.layoutDemo.notice == "" {
		t.Fatal("keyboard confirmation blocked")
	}
	a.layoutDemo.notice = ""
	a.receive(input{x: 60, y: 10})
	a.release(a.under(), a.under())
	if a.layoutDemo.notice == "" {
		t.Fatal("moved pointer blocked")
	}
}
