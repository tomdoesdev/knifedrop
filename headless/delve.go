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

var errNoRow = errors.New("there's no board here")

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
		return sim.Command{}, errNoRow
	}
	switch {
	case l.Select != 0:
		return sim.Command{Kind: sim.SelectSlot, Place: l.Select}, nil
	case l.Undo:
		return sim.Command{Kind: sim.UndoPick}, nil
	case l.Commit:
		return sim.Command{Kind: sim.CommitLine}, nil
	case l.Force != "" || l.Swap != "":
		return l.stairMove(r.Delve)
	case l.Walk:
		return sim.Command{Kind: sim.WalkOn}, nil
	case l.Pick == pickNone:
		return sim.Command{Kind: sim.PickCard}, nil
	default:
		return l.pick(r.Delve)
	}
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
	case sim.SelectSlot:
		return Line{Select: c.Place}
	case sim.UndoPick:
		return Line{Undo: true}
	case sim.CommitLine:
		return Line{Commit: true}
	case sim.ReplaceSlot:
		return Line{Swap: RefTo(r.Delve.Find(c.Num)), In: c.Place}
	case sim.ForceSlot:
		return Line{Force: RefTo(r.Delve.Find(c.Num)), In: c.Place}
	case sim.PickCard:
		return recordPick(r.Delve, c)
	case sim.Reroll:
		return Line{Reroll: true}
	case sim.TakeOffer:
		return recordTake(r, c)
	case sim.WalkOn:
		return Line{Walk: true}
	}
	return Line{}
}

// DelveSetup with only an ID starts the authored dungeon. Stacks scripts the
// top of each pile. Shape and links select the older stair fixture format.
//
// A card can specify a team and level, for example "rats[debug_rat+debug_rat]:2".
type DelveSetup struct {
	Stacks [][]string `json:"stacks,omitempty"`
	Shape  *sim.Board `json:"shape,omitempty"`
	Links  [][]int    `json:"links,omitempty"`
	ID     string     `json:"id"`
	Level  int        `json:"level,omitempty"`
	Row    []string   `json:"row,omitempty"` // every place on the board, a floor at a time. An empty one is ""
	Hand   []string   `json:"hand,omitempty"`
	Deck   []string   `json:"deck,omitempty"` // the first one listed is drawn first
	Grids  []sim.Grid `json:"grids,omitempty"`
}

func (s DelveSetup) build(cat *sim.Catalog) (sim.DelveStart, error) {
	plan, ok := cat.FindDelve(s.ID)
	if !ok {
		return sim.DelveStart{}, noDelve(cat, s.ID)
	}
	if s.Stacks != nil || plan.Stacks != nil && !s.gridFields() {
		return s.stackStart(cat)
	}
	if plan.Stacks != nil && len(plan.Levels[0].Deck) == 0 {
		return sim.DelveStart{}, errors.New("this dungeon only supports stacks")
	}
	return s.boardStart(cat, plan)
}

// A scripted grid is only for fixtures that still exercise the old rules.
func (s DelveSetup) boardStart(cat *sim.Catalog, plan sim.DelvePlan) (sim.DelveStart, error) {
	if err := s.checkEnds(cat); err != nil {
		return sim.DelveStart{}, err
	}
	start := sim.DelveStart{ID: s.ID, Level: s.Level, Grids: s.Grids}
	start.Exact = s.Level != 0 || s.Row != nil || s.Hand != nil || s.Deck != nil || s.Grids != nil
	if start.Exact && s.Shape == nil && s.Links == nil {
		return start, errors.New("this recording uses the retired placement board; an exact stair needs a shape or links")
	}
	return s.stairStart(cat, start, plan)
}

func (s DelveSetup) checkEnds(cat *sim.Catalog) error {
	for _, g := range s.Grids {
		for _, id := range g.Ends {
			if !id.Known(cat) || !id.Kind(cat).CanEnd() {
				return fmt.Errorf("%q can't be at the end of a grid", id)
			}
		}
	}
	return nil
}

// fill reads everything that's written as text.
func (s DelveSetup) fill(cat *sim.Catalog, start *sim.DelveStart) error {
	var err error
	for _, pile := range []struct {
		from []string
		to   *[]*sim.DelveCard
	}{{s.Row, &start.Row}, {s.Hand, &start.Hand}, {s.Deck, &start.Deck}} {
		if *pile.to, err = readDelveCards(cat, pile.from); err != nil {
			return err
		}
	}
	return nil
}

func readDelveCards(cat *sim.Catalog, texts []string) ([]*sim.DelveCard, error) {
	var cards []*sim.DelveCard
	for _, text := range texts {
		c, err := readDelveCard(cat, text)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c) // which is nil for an empty square
	}
	return cards, nil
}

func readDelveCard(cat *sim.Catalog, text string) (*sim.DelveCard, error) {
	if text == "" {
		return nil, nil
	}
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

// A fixed lineup overrides one slot. A pair must still fit in the active ranks.
func checkTeam(cat *sim.Catalog, c *sim.DelveCard) error {
	if len(c.Band) > 0 && (c.Kind(cat).Kind != sim.Monsters || len(c.Band) > 3) {
		return fmt.Errorf("%s: only monsters can specify a team of up to three", c.ID)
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

// Expectations compare the visible level and guard marker, independently of team overrides.
func writeDelveCard(c *sim.DelveCard) string {
	if c == nil {
		return ""
	}
	text := string(c.ID)
	if c.Level > 1 {
		text += fmt.Sprintf(":%d", c.Level)
	}
	if c.Fixed {
		text += "!"
	}
	return text
}

func writeDelveCards(cards []*sim.DelveCard) []string {
	var texts []string
	for _, c := range cards {
		texts = append(texts, writeDelveCard(c))
	}
	return texts
}

// ExpectDelve checks the board, and everything around it.
type ExpectDelve struct {
	Stacks    *ExpectStacks `json:"stacks,omitempty"`
	Line      []string      `json:"line,omitempty"`
	Reachable []int         `json:"reachable,omitempty"`
	Extra     []string      `json:"extra,omitempty"`
	Level     *int          `json:"level,omitempty"`
	Round     *int          `json:"round,omitempty"`
	Phase     sim.Phase     `json:"phase,omitempty"`
	Row       []string      `json:"row,omitempty"`    // the visible cards in slot order, with levels and guard marks
	Hand      []string      `json:"hand,omitempty"`   // in any order
	Offer     *int          `json:"offer,omitempty"`  // how many cards you can pick from, in an unknown memory
	Picks     *int          `json:"picks,omitempty"`  // and how many of them you can take
	Copies    []sim.CardID  `json:"copies,omitempty"` // the equipment you're choosing from, or that's on sale, if you have some already
	Deck      *int          `json:"deck,omitempty"`   // how many are left
	At        sim.StopID    `json:"at,omitempty"`     // the stop you're at
	Grids     []sim.Grid    `json:"grids,omitempty"`  // what each one on this level ends with
	Seen      *int          `json:"threat_level,omitempty"`
	Collars   *int          `json:"collars,omitempty"`
	Door      *bool         `json:"keeper,omitempty"` // the Keeper's on the board
	Ahead     *ExpectAhead  `json:"ahead,omitempty"`
	ExpectVisit
}

// ExpectAhead checks what you're told would happen if you walked the board.
type ExpectAhead struct {
	Danger   []int    `json:"danger,omitempty"` // for each fight in walking order
	Rested   []bool   `json:"rested,omitempty"`
	Prizes   []string `json:"prizes,omitempty"` // what each would give you, in the order you walk them
	Memories *int     `json:"memories,omitempty"`
	Health   *int     `json:"health,omitempty"`
	Threat   *int     `json:"threat,omitempty"`
	Items    *int     `json:"items,omitempty"`
	Keeper   *bool    `json:"keeper,omitempty"` // threat would fill up
	Fights   []string `json:"fights,omitempty"` // who's in each, such as "2 Rats, Ogre"
}

func (want ExpectDelve) check(m *mismatches, r *sim.Run) {
	d := r.Delve
	if d == nil {
		*m = append(*m, errNoRow)
		return
	}
	same(m, "level", d.Level, want.Level)
	same(m, "round of the board", d.Round, want.Round)
	same(m, "phase", d.Phase, unlessEmpty(want.Phase))
	if want.Stacks != nil {
		want.Stacks.check(m, r)
	}
	if want.Copies != nil {
		m.cards("copies on offer", copiesFound(r), want.Copies)
	}
	sameList(m, "row", writeDelveCards(d.Row), want.Row)
	want.checkHand(m, r)
	want.choosing(m, d)
	want.ExpectVisit.check(m, r)
	same(m, "board's deck", len(d.Deck), want.Deck)
	want.checkTravel(m, d.Travel)
	same(m, "threat level", d.Seen, want.Seen)
	same(m, "collars", d.Collars, want.Collars)
	same(m, "keeper", d.Door, want.Door)
	if want.Ahead != nil {
		want.Ahead.check(m, r.Ahead())
	}
}

func (want ExpectDelve) checkTravel(m *mismatches, t sim.Travel) {
	at := sim.StopID("")
	if t.Visit != nil {
		at = t.Visit.Stop
	}
	same(m, "the stop you're at", at, unlessEmpty(want.At))
	sameList(m, "what each grid ends with", endsOf(t.Grids), endsOf(want.Grids))
}

func endsOf(grids []sim.Grid) []string {
	var all []string
	for _, g := range grids {
		all = append(all, fmt.Sprint(g.Ends))
	}
	return all
}

func (want ExpectAhead) check(m *mismatches, a sim.Ahead) {
	same(m, "health ahead", a.Health, want.Health)
	same(m, "threat ahead", a.Threat, want.Threat)
	same(m, "items ahead", a.Items, want.Items)
	same(m, "the Keeper coming", a.Keeper, want.Keeper)
	var fights []string
	var danger []int
	var rested []bool
	for _, c := range a.Clashes {
		fights = append(fights, c.Names())
		danger = append(danger, c.Danger)
		rested = append(rested, c.Rested)
	}
	want.pays(m, a)
	sameList(m, "danger ahead", danger, want.Danger)
	sameList(m, "arriving rested", rested, want.Rested)
	sameList(m, "fights ahead", fights, want.Fights)
}

// pays is what you'd earn on the way.
func (want ExpectAhead) pays(m *mismatches, a sim.Ahead) {
	same(m, "memories ahead", a.Memories, want.Memories)
	var prizes []string
	for _, p := range a.Prizes {
		prizes = append(prizes, strings.Join(p.Gives, ", "))
	}
	sameList(m, "prizes ahead", prizes, want.Prizes)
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

// sortedIfAny is still nil if it was left out, so it isn't checked.
func sortedIfAny(names []string) []string {
	names = slices.Clone(names)
	slices.Sort(names)
	return names
}
