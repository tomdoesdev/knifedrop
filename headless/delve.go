package headless

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"knifedrop/sim"
)

// CardRef is one of the board's cards, or a combat card, by name. If you have
// several the same, add the number to say which, such as "rats#12".
type CardRef string

const pickNone CardRef = "none"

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
func (ref CardRef) in(where string, pile []sim.Card) (int, error) {
	name, num, exact, err := ref.parts()
	if err != nil {
		return 0, err
	}
	if !exact {
		found, err := find(where, pile, sim.CardID(name))
		if err != nil {
			return 0, err
		}
		return found[0], nil
	}
	i := slices.IndexFunc(pile, func(c sim.Card) bool { return string(c.ID) == name && c.Num == num })
	if i < 0 {
		return 0, fmt.Errorf("%s isn't in your %s: %v", ref, where, pile)
	}
	return i, nil
}

// find is which cards it could mean.
func (ref CardRef) find(d *sim.Delve) ([]*sim.DelveCard, error) {
	name, num, exact, err := ref.parts()
	if err != nil {
		return nil, err
	}
	if id := sim.DelveCardID(name); !id.Known() {
		return nil, fmt.Errorf("there's no card for the board called %q", name)
	}
	found := slices.DeleteFunc(d.Shown(), func(c *sim.DelveCard) bool { return string(c.ID) != name || exact && c.Num != num })
	if len(found) == 0 {
		return nil, fmt.Errorf("you don't have %s", ref)
	}
	return found, nil
}

// delve finds the command a line means. If a name could mean several cards, it's
// the first one that would work.
func (l Line) delve(r *sim.Run) (sim.Command, error) {
	if r.Delve == nil {
		return sim.Command{}, errNoRow
	}
	if r.Delve.Stair != nil && (l.Put != "" || l.Back != "" || l.Reset) {
		return sim.Command{}, errors.New("this command uses the retired placement board")
	}
	return l.boardAction(r)
}

func (l Line) boardAction(r *sim.Run) (sim.Command, error) {
	c := sim.Command{Place: l.In}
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
	case l.Go != 0:
		return sim.Command{Kind: sim.TakePath, Num: l.Go}, nil
	case l.Open:
		return sim.Command{Kind: sim.OpenUp}, nil
	case l.Reset:
		return sim.Command{Kind: sim.ResetBoard}, nil
	case l.Pick == pickNone:
		return sim.Command{Kind: sim.PickCard}, nil
	case l.Put != "":
		c.Kind = sim.PlaceCard
	case l.Back != "":
		c.Kind = sim.TakeBack
	default:
		return l.pick(r.Delve)
	}
	found, err := cmp.Or(l.Put, l.Back).find(r.Delve)
	if err != nil {
		return c, err
	}
	for _, each := range found {
		if c.Num = each.Num; r.Check(c) == nil {
			return c, nil
		}
	}
	c.Num = found[0].Num
	return c, nil
}

// pick finds a card or a memory fragment in what you've found.
func (l Line) pick(d *sim.Delve) (sim.Command, error) {
	c := sim.Command{Kind: sim.PickCard}
	if len(d.Found) == 0 {
		return c, nil // the rules say why not
	}
	names := foundNames(d.Found[0])
	i := slices.Index(names, l.Pick)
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
	return Line{Pick: foundNames(d.Found[0])[c.Num-1]}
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
	case sim.TakePath:
		return Line{Go: c.Num}
	case sim.OpenUp:
		return Line{Open: true}
	case sim.ResetBoard:
		return Line{Reset: true}
	}
	ref := RefTo(r.Delve.Find(c.Num))
	switch c.Kind {
	case sim.PlaceCard:
		return Line{Put: ref, In: c.Place}
	case sim.TakeBack:
		return Line{Back: ref}
	}
	return Line{}
}

// DelveSetup is which dungeon to walk. With only an ID, it's the whole thing.
// Anything else sets out exactly one round, and nothing you didn't ask for. The path
// is every stop on the way to the stairs, and you're already on your way to the first.
//
// A card is its name, then its level if it isn't 1, then "x" and how big a group of
// monsters is if that isn't 1, then "!" if it's fixed, such as "rats:2x3!", or "^" if the
// dungeon put it there and you can't leave it out. An empty place is "".
type DelveSetup struct {
	Shape *sim.Board `json:"shape,omitempty"`
	Links [][]int    `json:"links,omitempty"`
	ID    string     `json:"id"`
	Level int        `json:"level,omitempty"`
	Row   []string   `json:"row,omitempty"` // every place on the board, a floor at a time
	Hand  []string   `json:"hand,omitempty"`
	Deck  []string   `json:"deck,omitempty"` // the first one listed is drawn first
	Path  []string   `json:"path,omitempty"`
	Asks  []string   `json:"asks,omitempty"` // what each floor asks for, from the top. Without it, none of them do
}

func (s DelveSetup) build() (sim.DelveStart, error) {
	plan, ok := sim.FindDelve(s.ID)
	if !ok {
		return sim.DelveStart{}, noDelve(s.ID)
	}
	start := sim.DelveStart{ID: s.ID, Level: s.Level}
	start.Exact = s.Level != 0 || s.Row != nil || s.Hand != nil || s.Deck != nil || s.Path != nil || s.Asks != nil
	if s.Shape != nil || s.Links != nil || !start.Exact {
		return s.stairStart(start, plan)
	}
	if err := s.fits(plan); err != nil {
		return start, err
	}
	return start, s.fill(&start)
}

// fill reads everything that's written as text.
func (s DelveSetup) fill(start *sim.DelveStart) error {
	var err error
	if start.Path, err = readPath(s.Path); err != nil {
		return err
	}
	if start.Asks, err = readAsks(s.Asks); err != nil {
		return err
	}
	for _, pile := range []struct {
		from []string
		to   *[]*sim.DelveCard
	}{{s.Row, &start.Row}, {s.Hand, &start.Hand}, {s.Deck, &start.Deck}} {
		if *pile.to, err = readDelveCards(pile.from); err != nil {
			return err
		}
	}
	return checkPiles(*start)
}

// readPath reads stops such as "camp", or "elite:ogre" if it says who's waiting there.
func readPath(texts []string) ([]sim.Stop, error) {
	var path []sim.Stop
	for _, text := range texts {
		id, guard, guarded := strings.Cut(text, ":")
		stop := sim.Stop{ID: sim.StopID(id), Guard: sim.DelveCardID(guard)}
		if !stop.ID.Known() {
			return nil, fmt.Errorf("there's nothing on a map called %q", id)
		}
		if guarded && !stop.Guard.Known() {
			return nil, fmt.Errorf("there's no card for the board called %q", guard)
		}
		path = append(path, stop)
	}
	return path, nil
}

func readAsks(texts []string) ([]sim.Ask, error) {
	if floors := sim.FixtureBoard().Floors; len(texts) != 0 && len(texts) != floors {
		return nil, fmt.Errorf("asks needs one for each of %d floors", floors)
	}
	var asks []sim.Ask
	for _, text := range texts {
		id := sim.AskID(text)
		if !id.Known() {
			return nil, fmt.Errorf("there's nothing a floor can ask for called %q", text)
		}
		asks = append(asks, sim.Ask{ID: id})
	}
	return asks, nil
}

// fits checks that there's room for everything.
func (s DelveSetup) fits(plan sim.DelvePlan) error {
	switch {
	case s.Level < 0 || s.Level > len(plan.Levels):
		return fmt.Errorf("levels go from 1 to %d, not %d", len(plan.Levels), s.Level)
	case len(s.Row) > sim.FixtureBoard().Places():
		return fmt.Errorf("there are only %d places on the board", sim.FixtureBoard().Places())
	}
	return nil
}

// checkPiles checks that every card could be where it is.
func checkPiles(start sim.DelveStart) error {
	if slices.Contains(slices.Concat(start.Hand, start.Deck), nil) {
		return errors.New("only the board can have an empty place")
	}
	return nil
}

func readDelveCards(texts []string) ([]*sim.DelveCard, error) {
	var cards []*sim.DelveCard
	for _, text := range texts {
		c, err := readDelveCard(text)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func readDelveCard(text string) (*sim.DelveCard, error) {
	if text == "" {
		return nil, nil
	}
	rest, fixed := strings.CutSuffix(text, "!")
	rest, forced := strings.CutSuffix(rest, "^")
	rest, band, err := cutBand(rest)
	if err != nil {
		return nil, err
	}
	rest, size := cutSize(rest)
	name, number, leveled := strings.Cut(rest, ":")
	c := &sim.DelveCard{ID: sim.DelveCardID(name), Level: 1, Band: band, Fixed: fixed, Forced: forced}
	if leveled {
		n, err := strconv.Atoi(number)
		if err != nil || n < 1 || n > sim.TopLevel {
			return nil, fmt.Errorf("%s: levels go from 1 to %d", text, sim.TopLevel)
		}
		c.Level = n
	}
	if !c.ID.Known() {
		return nil, fmt.Errorf("there's no card for the board called %q", name)
	}
	return c, setSize(c, size)
}

// cutBand takes out exactly who's in a group, such as "[rat+rat]", or nil if it doesn't say.
func cutBand(text string) (rest string, band []sim.EnemyID, err error) {
	before, inside, given := strings.Cut(text, "[")
	if !given {
		return text, nil, nil
	}
	inside, after, _ := strings.Cut(inside, "]")
	for _, name := range strings.Split(inside, "+") {
		id := sim.EnemyID(name)
		if !id.Known() {
			return "", nil, fmt.Errorf("%s: there's no enemy called %q", text, name)
		}
		band = append(band, id)
	}
	return before + after, band, nil
}

// cutSize takes the size of a group off the end, or 0 if it doesn't say.
func cutSize(text string) (rest string, size int) {
	i := strings.LastIndex(text, "x")
	if i < 0 {
		return text, 0
	}
	n, err := strconv.Atoi(text[i+1:])
	if err != nil {
		return text, 0 // it's part of the name
	}
	return text[:i], n
}

// setSize is always 1 if you didn't ask, so nothing's left to luck.
func setSize(c *sim.DelveCard, size int) error {
	monsters := c.Kind().Kind == sim.Monsters
	if size != 0 && (!monsters || size < 1 || size > sim.TopSize) {
		return fmt.Errorf("%s: only monsters come in groups, from 1 to %d", c.ID, sim.TopSize)
	}
	if monsters {
		c.Size = max(1, size)
	}
	return nil
}

// writeDelveCard is the same thing backwards, with "*" for how many are merged,
// "+" for the card it's looking after.
func writeDelveCard(c *sim.DelveCard) string {
	if c == nil {
		return ""
	}
	text := string(c.ID) + writeMarks(c)
	if c.Given != nil {
		text += "+" + writeDelveCard(c.Given)
	}
	return text
}

// writeMarks is everything about the card itself that comes after its name.
func writeMarks(c *sim.DelveCard) string {
	text := ""
	for _, mark := range []struct {
		applies bool
		text    string
	}{
		{c.Level > 1, fmt.Sprintf(":%d", c.Level)}, {c.Size > 1, fmt.Sprintf("x%d", c.Size)}, {c.Fixed, "!"}, {c.Forced, "^"}, {len(c.Pile) > 0, fmt.Sprintf("*%d", len(c.Pile)+1)},
	} {
		if mark.applies {
			text += mark.text
		}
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
	Line      []string        `json:"line,omitempty"`
	Reachable []int           `json:"reachable,omitempty"`
	Extra     []string        `json:"extra,omitempty"`
	Level     *int            `json:"level,omitempty"`
	Round     *int            `json:"round,omitempty"`
	Phase     sim.Phase       `json:"phase,omitempty"`
	Row       []string        `json:"row,omitempty"`    // every place, written the same way as a setup. "rats*2" is two merged cards
	Hand      []string        `json:"hand,omitempty"`   // in any order
	Offer     *int            `json:"offer,omitempty"`  // how many cards you can pick from, in an unknown memory
	Picks     *int            `json:"picks,omitempty"`  // and how many of them you can take
	Facing    map[string]bool `json:"facing,omitempty"` // every challenge this fight counts towards, and whether you're keeping to it
	Deck      *int            `json:"deck,omitempty"`   // how many are left
	At        sim.StopID      `json:"at,omitempty"`     // the last stop you reached
	To        sim.StopID      `json:"to,omitempty"`     // the one you're on your way to
	Seen      *int            `json:"threat_level,omitempty"`
	Collars   *int            `json:"collars,omitempty"`
	Door      *bool           `json:"keeper,omitempty"`    // the Keeper's on the board
	Asks      []sim.AskID     `json:"asks,omitempty"`      // what each floor asks for
	Follows   []sim.EnemyID   `json:"following,omitempty"` // who will be in your next fight
	Kept      []string        `json:"kept,omitempty"`      // the cards you gave away, which come back next round
	Met       []bool          `json:"met,omitempty"`       // and whether it has that
	Ahead     *ExpectAhead    `json:"ahead,omitempty"`
	ExpectVisit
}

// ExpectAhead checks what you're told would happen if you walked the board.
type ExpectAhead struct {
	Danger   []int    `json:"danger,omitempty"` // for each fight in walking order
	Tired    []bool   `json:"tired,omitempty"`
	Rested   []bool   `json:"rested,omitempty"`
	Rests    []int    `json:"rests,omitempty"`  // the empty places where you'd catch your breath, from 1
	Prizes   []string `json:"prizes,omitempty"` // what each would give you, in the order you walk them
	Odds     []string `json:"odds,omitempty"`   // of each gamble, such as "3 of 4"
	Judged   []int    `json:"judged,omitempty"` // the places with a challenge you'd be judged on, from 1
	Memories *int     `json:"memories,omitempty"`
	Health   *int     `json:"health,omitempty"`
	Threat   *int     `json:"threat,omitempty"`
	Strain   *int     `json:"strain,omitempty"`
	Items    *int     `json:"items,omitempty"`
	Keeper   *bool    `json:"keeper,omitempty"` // threat would fill up
	Fights   []string `json:"fights,omitempty"` // who's in each, such as "2 Rats, Ogre"
	Links    []string `json:"links,omitempty"`  // how each place is joined to the one before it
	Above    []string `json:"above,omitempty"`  // and to the one above it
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
	sameList(m, "row", writeDelveCards(d.Row), want.Row)
	want.checkHand(m, r)
	want.choosing(m, d)
	want.facing(m, r)
	want.asked(m, d)
	want.ExpectVisit.check(m, r)
	sameList(m, "following you", append([]sim.EnemyID{}, d.Following...), want.Follows)
	sameList(m, "cards you gave away", writeDelveCards(d.Kept), want.Kept)
	same(m, "board's deck", len(d.Deck), want.Deck)
	same(m, "last stop", d.Here().ID, unlessEmpty(want.At))
	same(m, "heading to", d.Heading().ID, unlessEmpty(want.To))
	same(m, "threat level", d.Seen, want.Seen)
	same(m, "collars", d.Collars, want.Collars)
	same(m, "keeper", d.Door, want.Door)
	if want.Ahead != nil {
		want.Ahead.check(m, r.Ahead())
		want.Ahead.odds(m, r.Odds())
	}
}

func (want ExpectAhead) check(m *mismatches, a sim.Ahead) {
	same(m, "health ahead", a.Health, want.Health)
	same(m, "threat ahead", a.Threat, want.Threat)
	same(m, "Strain ahead", a.Strain, want.Strain)
	same(m, "items ahead", a.Items, want.Items)
	same(m, "the Keeper coming", a.Keeper, want.Keeper)
	var fights []string
	var danger []int
	var tired, rested []bool
	for _, c := range a.Clashes {
		fights = append(fights, c.Names())
		danger = append(danger, c.Danger)
		tired, rested = append(tired, c.Tired), append(rested, c.Rested)
	}
	want.pays(m, a)
	sameList(m, "danger ahead", danger, want.Danger)
	sameList(m, "arriving tired", tired, want.Tired)
	sameList(m, "arriving rested", rested, want.Rested)
	sameList(m, "fights ahead", fights, want.Fights)
	sameList(m, "links", a.Links, want.Links)
	sameList(m, "links above", a.Above, want.Above)
}

func (want ExpectAhead) odds(m *mismatches, all []sim.Odds) {
	var odds []string
	for _, o := range all {
		odds = append(odds, o.String())
	}
	sameList(m, "odds ahead", odds, want.Odds)
}

// pays is what you'd earn on the way, and what you'd be judged on.
func (want ExpectAhead) pays(m *mismatches, a sim.Ahead) {
	same(m, "memories ahead", a.Memories, want.Memories)
	var prizes []string
	var judged, rests []int
	for _, p := range a.Prizes {
		prizes = append(prizes, strings.Join(p.Gives, ", "))
	}
	for _, j := range a.Judged {
		judged = append(judged, j.Place+1)
	}
	for _, i := range a.Rests {
		rests = append(rests, i+1)
	}
	sameList(m, "prizes ahead", prizes, want.Prizes)
	sameList(m, "challenges ahead", judged, want.Judged)
	sameList(m, "rests ahead", rests, want.Rests)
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

// asked is what each floor asks for.
func (want ExpectDelve) asked(m *mismatches, d *sim.Delve) {
	var asks []sim.AskID
	var met []bool
	for i, a := range d.Asked() {
		asks, met = append(asks, d.Asks[i].ID), append(met, a.Met)
	}
	sameList(m, "what the floors ask for", asks, want.Asks)
	sameList(m, "what they have", met, want.Met)
}

func (want ExpectDelve) facing(m *mismatches, r *sim.Run) {
	got := map[string]bool{}
	for _, f := range r.Facing() {
		got[string(f.Card.ID)] = f.Kept
	}
	if want.Facing != nil && !maps.Equal(got, want.Facing) {
		m.add("challenges", got, want.Facing)
	}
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
