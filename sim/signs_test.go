package sim

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"knifedrop/internal/check"
)

var digits = regexp.MustCompile(`\d+`)

// places are numbers that aren't amounts, so no sign has to show them: which rank it is, and
// the one turn that a delay always takes.
var places = regexp.MustCompile(`ranks? \d( (to|and|or) \d)?|by 1 turn`)

// numbers is each one a line of signs has, and any that its coins stand for.
func numbers(lines []Signs) map[string]bool {
	cat := testCatalog()
	seen := map[string]bool{}
	for _, s := range slices.Concat(lines...) {
		if s.Coin {
			maps.Copy(seen, numbers(AuraID(s.Means).Kind(cat).signs(&cat.content, 1, theyHave)))
		}
		for _, n := range []int{s.N, -s.N, s.Times, s.Turns} {
			seen[strconv.Itoa(n)] = true
		}
	}
	return seen
}

// Every card fits its signs on its face.
func TestCardsHaveSigns(t *testing.T) {
	for id, c := range testCatalog().cards {
		check.ErrorIf(t, len(c.Signs) == 0 || len(c.Signs) > mostLines, "%s has %d lines of signs, and it should be from 1 to %d", id, len(c.Signs), mostLines)
	}
}

// Three spirits and something else would be 4 lines, so the spirits share one.
func TestCoinsShareALineWhenTheyHaveTo(t *testing.T) {
	const gains = `gain("debug_bear"), gain("debug_hawk"), gain("debug_wolf")`
	cat := withContent(t, `card { id = "debug_three_coins", name = "Three", cost = 1, on_use = { `+gains+` } }
		card { id = "debug_four_lines", name = "Four", cost = 1, on_use = { `+gains+` }, while_used = { effects = { debug_waking = true } } }`)
	for id, want := range map[CardID]int{"debug_three_coins": 3, "debug_four_lines": 2} {
		check.ErrorIf(t, len(cat.cards[id].Signs) != want, "%s has %d lines, want %d: %v", id, len(cat.cards[id].Signs), want, cat.cards[id].Signs)
	}
}

// A card says the same thing twice, so its two faces have to agree.
func TestSignsSayWhatTheWordsDo(t *testing.T) {
	for id, c := range testCatalog().cards {
		if n, ok := unsigned(c); ok {
			t.Errorf("%s says %q, but its signs are %v, with no %s", id, c.Text, c.Signs, n)
		}
	}
}

// unsigned is a number in a card's words that isn't in its signs, if there is one. A negative
// card's words are typed in, so they could say anything.
func unsigned(c CardKind) (string, bool) {
	if c.Negative() {
		return "", false
	}
	seen := numbers(c.Signs)
	return find(digits.FindAllString(places.ReplaceAllString(c.Text, ""), -1), func(n string) bool { return !seen[n] && !alwaysTrue(n, c) })
}

// alwaysTrue is for a number that's part of what a sign means, such as how far a push goes, or
// drawing a card, which doesn't say 1.
func alwaysTrue(n string, c CardKind) bool {
	means := func(what string, always int) bool {
		return n == strconv.Itoa(always) && slices.Contains(slices.Concat(c.Signs...), Sign{Means: what})
	}
	return means(SignPushing, pushRanks) || means(SignDrawing, 1) || means(SignBonusCard, 1) || n == strconv.Itoa(c.Charges)
}

func TestOneCardNeedsNoNumber(t *testing.T) {
	c := CardKind{Text: "draw 1 card", Signs: []Signs{{{Means: SignDrawing}}}}
	if n, ok := unsigned(c); ok {
		t.Errorf("the sign for drawing a card already means %s", n)
	}
	c.Text = "draw 2 cards"
	if _, ok := unsigned(c); !ok {
		t.Error("it should need a number to mean 2")
	}
}

// Nothing can be added to the game without a way to show it.
func TestEverythingHasSigns(t *testing.T) {
	cat := testCatalog()
	silent := map[string]bool{}
	for id, a := range cat.auras {
		// Players never see a hidden one, so it has nothing to show.
		silent["the aura "+string(id)] = !a.Hidden && len(a.signs(&cat.content, 1, theyHave)) == 0
	}
	for _, k := range cat.DelveCards() {
		if len(cat.stops[StopID(k.ID)].OneOf) > 0 {
			continue // it turns into one of those as soon as you can see it
		}
		silent["the board's "+string(k.ID)] = len((&DelveCard{ID: k.ID, Level: 1}).Signs(cat)) == 0
	}
	nobodySilent(t, silent)
}

func TestEveryoneHasSigns(t *testing.T) {
	cat := testCatalog()
	silent := map[string]bool{}
	for id, k := range cat.enemies {
		silent["the enemy "+string(id)] = slices.ContainsFunc(k.plan, func(m Move) bool { return len(m.signs(cat, m.Damage)) == 0 })
	}
	for id, k := range cat.stops {
		silent["the stop "+string(id)] = len(k.OneOf) == 0 && len(k.Signs(cat, 1)) == 0
	}
	nobodySilent(t, silent)
}

func nobodySilent(t *testing.T, silent map[string]bool) {
	t.Helper()
	for what, is := range silent {
		check.ErrorIf(t, is, "%s says nothing in signs", what)
	}
}

// Everything that's a sign is a word we know, an aura, or a card, so a client can draw it.
func TestSignsAreKnown(t *testing.T) {
	cat := testCatalog()
	var all []Signs
	for _, c := range cat.cards {
		all = append(all, c.Signs...)
	}
	for _, id := range slices.Collect(maps.Keys(cat.auras)) {
		all = append(all, id.Kind(cat).signs(&cat.content, 1, theyHave)...)
	}
	for _, s := range slices.Concat(all...) {
		check.ErrorIf(t, !s.known(), "nobody knows what %q means", s.Means)
	}
}

func (s Sign) known() bool {
	if s.Coin {
		return AuraID(s.Means).Known(testCatalog())
	}
	return slices.Contains(meanings, s.Means)
}

func TestReadSigns(t *testing.T) {
	cat := testCatalog()
	for text, want := range map[string]string{
		"5 danger > +1 items":   "5 danger > +1 items",
		"overexert > no lock":   "overexert > no lock",
		"n breath":              "7 exertion back",
		"-n exertion or damage": "-7 exertion or damage",
	} {
		if line, err := readSigns(text, 7); err != nil || line.String(cat) != want {
			t.Errorf("%q became %q, and not %q: %v", text, line.String(cat), want, err)
		}
	}
	for _, wrong := range []string{"", "3", "damage 3", "3 bananas"} {
		if line, err := readSigns(wrong, 1); err == nil {
			t.Errorf("%q became %v", wrong, line)
		}
	}
}

// An enemy's plan says how hard it'll really hit, and not only what's in the file.
func TestPlanSigns(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_rat", 0))
	f.giveAura(f.Enemies[0].num, "fierce", 2, Term{})
	if lines := f.PlanSigns(f.Enemies[0]); len(lines) != 1 || lines[0].String(cat) != "5 damage" {
		t.Errorf("a Fierce rat's signs are %v", lines)
	}
	f.giveAura(f.Enemies[0].num, "stunned", 1, Term{})
	if lines := f.PlanSigns(f.Enemies[0]); len(lines) != 2 || lines[0].String(cat) != "(stunned)" {
		t.Errorf("a stunned rat's signs are %v", lines)
	}
}
