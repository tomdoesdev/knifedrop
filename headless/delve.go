package headless

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"knifedrop/sim"
)

// CardRef is one of the board's cards, or a combat card, by name. If you have
// several the same, add the number to say which, such as "rats#12".
type CardRef string

const pickNone CardRef = "none"

// A literal reward named none must round-trip separately from declining it.
const literalNone CardRef = "none#1"

var errNoDelve = errors.New("you aren't in a dungeon")

// RefTo names one particular card.
func RefTo(c *sim.DelveCard) CardRef { return numbered(c.ID, c.Num) }

func numbered[ID ~string](id ID, num int) CardRef { return CardRef(fmt.Sprintf("%s#%d", id, num)) }

// parts is the name, and the number if it has one.
func (ref CardRef) parts() (name string, num int, exact bool, err error) {
	name, number, exact := strings.Cut(string(ref), "#")
	if !exact {
		return name, 0, false, nil
	}
	num, err = strconv.Atoi(number)
	if err != nil {
		return name, 0, true, fmt.Errorf("%q isn't a card's number", number)
	}
	return name, num, true, nil
}

// in is where it is in your hand or equipped. Without a number, it's the first with that
// name that's your own.
func (ref CardRef) in(cat *sim.Catalog, where string, pile []sim.Card) (int, error) {
	i, err := ref.notIn(cat, nil, pile)
	if err == nil && i < 0 {
		return 0, fmt.Errorf("%s isn't in your %s: %v", ref, where, pile)
	}
	return i, err
}

// delve finds the command a line means. If a name could mean several cards, it's
// the first one that would work.
func (l Line) delve(r *sim.Run) (sim.Command, error) {
	if r.Delve == nil {
		return sim.Command{}, errNoDelve
	}
	if l.Pick == pickNone {
		return sim.Command{Kind: sim.PickCard}, nil
	}
	return l.pick(r.Delve)
}

// pick finds a card or a memory fragment in what you've found.
func (l Line) pick(d *sim.Delve) (sim.Command, error) {
	c := sim.Command{Kind: sim.PickCard}
	if len(d.Found) == 0 {
		return c, nil // the rules say why not
	}
	names := foundNames(d.Found[0])
	pick := l.Pick
	if pick == literalNone {
		pick = pickNone
	}
	i := slices.Index(names, pick)
	if i < 0 {
		return c, fmt.Errorf("%s isn't one of the cards you've found: %v", l.Pick, names)
	}
	c.Num = i + 1
	return c, nil
}

// recordPick is a card you've found, or none of them.
func recordPick(d *sim.Delve, c sim.Command) Line {
	if c.Num == 0 {
		return Line{Pick: pickNone}
	}
	pick := foundNames(d.Found[0])[c.Num-1]
	if pick == pickNone {
		pick = literalNone
	}
	return Line{Pick: pick}
}

// foundNames is everything you're choosing between.
func foundNames(found sim.Found) []CardRef {
	var names []CardRef
	for _, id := range found.Cards {
		names = append(names, CardRef(id))
	}
	for _, id := range found.Fragments {
		names = append(names, CardRef(id))
	}
	return names
}

func recordDelve(r *sim.Run, c sim.Command) Line {
	switch c.Kind {
	case sim.UseStack, sim.UseTool:
		return Line{Stack: c.Stack, Source: c.Source, Tool: c.Tool}
	case sim.PassStack:
		return Line{Pass: c.Stack, Source: c.Source}
	case sim.LeaveStop:
		return Line{Leave: true}
	case sim.FaceKeeper:
		return Line{Keeper: true}
	case sim.PickCard:
		return recordPick(r.Delve, c)
	case sim.Reroll:
		return Line{Reroll: true}
	case sim.TakeOffer:
		return recordTake(r, c)
	}
	return Line{}
}

func readDelveCards(cat *sim.Catalog, texts []string) ([]*sim.DelveCard, error) {
	var cards []*sim.DelveCard
	for _, text := range texts {
		c, err := readDelveCard(cat, text)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func readDelveCard(cat *sim.Catalog, text string) (*sim.DelveCard, error) {
	rest, band, err := cutBand(cat, text)
	if err != nil {
		return nil, err
	}
	name, number, leveled := strings.Cut(rest, ":")
	c := &sim.DelveCard{ID: sim.DelveCardID(name), Level: 1, Band: band}
	if leveled {
		n, err := strconv.Atoi(number)
		if err != nil || n < 1 || n > sim.TopLevel {
			return nil, fmt.Errorf("%s: levels go from 1 to %d", text, sim.TopLevel)
		}
		c.Level = n
	}
	if !c.ID.Known(cat) {
		return nil, fmt.Errorf("there's no card for the board called %q", name)
	}
	return c, checkTeam(cat, c)
}

// A card can say exactly who's in the fight, as long as they all fit in the line.
func checkTeam(cat *sim.Catalog, c *sim.DelveCard) error {
	if len(c.Band) > 0 && (c.Kind(cat).Kind != sim.Monsters || len(c.Band) > sim.Ranks) {
		return fmt.Errorf("%s: only monsters can specify a team, of up to %d", c.ID, sim.Ranks)
	}
	return nil
}

// cutBand takes out exactly who's in a group, such as "[rat+rat]", or nil if it doesn't say.
func cutBand(cat *sim.Catalog, text string) (rest string, band []sim.EnemyID, err error) {
	before, inside, given := strings.Cut(text, "[")
	if !given {
		return text, nil, nil
	}
	inside, after, closed := strings.Cut(inside, "]")
	if !closed {
		return "", nil, fmt.Errorf("%s: incomplete team", text)
	}
	for _, name := range strings.Split(inside, "+") {
		id := sim.EnemyID(name)
		if !id.Known(cat) {
			return "", nil, fmt.Errorf("%s: there's no enemy called %q", text, name)
		}
		band = append(band, id)
	}
	return before + after, band, nil
}

// ExpectDelve checks the dungeon, and what you're choosing from.
type ExpectDelve struct {
	Stacks  *ExpectStacks `json:"stacks,omitempty"`
	Level   *int          `json:"level,omitempty"`
	Phase   sim.Phase     `json:"phase,omitempty"`
	Offer   *int          `json:"offer,omitempty"`  // how many cards you can pick from, in an unknown memory
	Picks   *int          `json:"picks,omitempty"`  // and how many of them you can take
	Copies  []sim.CardID  `json:"copies,omitempty"` // the equipment you're choosing from, or that's on sale, if you have some already
	At      sim.StopID    `json:"at,omitempty"`     // the stop you're at
	Seen    *int          `json:"threat_level,omitempty"`
	Collars *int          `json:"collars,omitempty"`
	Door    *bool         `json:"keeper,omitempty"` // the Keeper's here
	ExpectVisit
}

func (want ExpectDelve) check(m *mismatches, r *sim.Run) {
	d := r.Delve
	if d == nil {
		*m = append(*m, errNoDelve)
		return
	}
	same(m, "level", d.Level, want.Level)
	same(m, "phase", d.Phase, unlessEmpty(want.Phase))
	if want.Stacks != nil {
		want.Stacks.check(m, r)
	}
	if want.Copies != nil {
		m.cards("copies on offer", copiesFound(r), want.Copies)
	}
	want.choosing(m, d)
	want.ExpectVisit.check(m, r)
	same(m, "the stop you're at", stopAt(d), unlessEmpty(want.At))
	same(m, "threat level", d.Seen, want.Seen)
	same(m, "collars", d.Collars, want.Collars)
	same(m, "keeper", d.Door, want.Door)
}

func stopAt(d *sim.Delve) sim.StopID {
	if d.Visit == nil {
		return ""
	}
	return d.Visit.Stop
}

// choosing is what's in the unknown memory you're looking at.
func (want ExpectDelve) choosing(m *mismatches, d *sim.Delve) {
	found := sim.Found{}
	if len(d.Found) > 0 {
		found = d.Found[0]
	}
	same(m, "cards offered", len(foundNames(found)), want.Offer)
	same(m, "cards you can take", found.Picks, want.Picks)
}

// sameList checks names in order, unless they were left out.
func sameList[T comparable](m *mismatches, what string, got, want []T) {
	if want != nil && !slices.Equal(got, want) {
		m.add(what, fmt.Sprintf("%#v", got), fmt.Sprintf("%#v", want))
	}
}
