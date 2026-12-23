package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	LightRadius   = 7 // how far you can see, unless something's lit
	brazierRadius = 5
	BashNoise     = 5  // the price of getting through an iron door without what it needs
	RelicNoise    = 20 // and of taking something the Keeper will miss
	ShrineQuiet   = 15
	bashEarshot   = 12
	relicEarshot  = 20
	restTurns     = 10
)

var (
	ErrNotExploring = errors.New("you aren't exploring")
	ErrChooseWay    = errors.New("nothing's next until you choose where to go")
	ErrWall         = errors.New("there's a wall in the way")
	ErrBrazier      = errors.New("that would burn")
	ErrLocked       = errors.New("that door is locked")
	ErrNotLocked    = errors.New("there's no locked door there")
	ErrNotHere      = errors.New("that isn't here")
	ErrNoGearHere   = errors.New("there's nothing like that here to use")
	ErrNoStairs     = errors.New("there are no stairs here")
	ErrNoShrine     = errors.New("there's no shrine here, or it's silent")
	ErrShrineHunted = errors.New("a shrine can't hide you from the Keeper")
	ErrNotSafe      = errors.New("not with that so close")
	ErrNoWay        = errors.New("you don't know a way there")
	ErrExplored     = errors.New("there's nowhere left to explore, unless it's past someone asleep")
)

// DungeonKind is a dungeon before anyone goes in, with every floor drawn as text.
// It's the same whether it was drawn by hand or by a DungeonPlan.
type DungeonKind struct{ Floors []FloorKind }

// FloorKind is one floor. Letters on its map stand for things in the legend, all
// of which are on bare stone.
type FloorKind struct {
	Name   string
	Map    Map
	Legend map[string]Thing
}

// Thing is what a letter stands for: items, some gear, or a pack of enemies, with
// one letter for each of them.
type Thing struct {
	Items   []CardID
	Gear    *GearKind
	Enemies []Enemy // with 0 health for the usual amount
	Asleep  bool
}

// Dungeon is the one you're in, as you've left it.
type Dungeon struct {
	Depth  int     `json:"depth"` // which floor you're on, from 0
	At     Point   `json:"at"`
	Turn   int     `json:"turn"`
	Floors []Floor `json:"floors"`
	Facing int     `json:"facing,omitempty"` // the pack you're fighting, by the number of its fight
	Keeper *Keeper `json:"keeper,omitempty"` // once he's hunting you
}

type Floor struct {
	Name  string  `json:"name"`
	Map   Map     `json:"map"`
	Known Map     `json:"known"` // what you remember, which might not be true
	Items []Lying `json:"items,omitempty"`
	Packs []Pack  `json:"packs,omitempty"`
}

// Lying is something on the ground.
type Lying struct {
	At      Point `json:"at"`
	Card    Card  `json:"card,omitzero"`
	Gear    *Gear `json:"gear,omitempty"` // instead of a card
	Seen    bool  `json:"seen,omitempty"`
	Visited bool  `json:"visited,omitempty"` // you've stood on it, so exploring won't go back for it
}

func (l Lying) Name() string {
	if l.Gear != nil {
		return l.Gear.Name()
	}
	return l.Card.Kind().Name
}

// Check looks at how a dungeon is drawn.
func (k DungeonKind) Check() error {
	if len(k.Floors) == 0 {
		return errors.New("there are no floors")
	}
	for i, f := range k.Floors {
		if err := f.check(i == len(k.Floors)-1); err != nil {
			return fmt.Errorf("floor %d: %w", i+1, err)
		}
	}
	return nil
}

func (f FloorKind) check(last bool) error {
	if len(f.Map) == 0 || f.Map.width() == 0 {
		return errors.New("the map is empty")
	}
	count := map[byte]int{}
	for y, row := range f.Map {
		if len(row) != f.Map.width() {
			return fmt.Errorf("row %d of the map is %d wide, but the first is %d", y+1, len(row), f.Map.width())
		}
		for x := range len(row) {
			tile := row[x]
			count[tile]++
			if _, letter := f.Legend[string(tile)]; tile == Unknown || tileNames[tile] == "" && !letter {
				return fmt.Errorf("%q in row %d of the map isn't a tile, or in the legend", tile, y+1)
			}
		}
	}
	down := 1
	if last {
		down = 0
	}
	if count[StairsUp] != 1 || count[StairsDown] != down {
		return fmt.Errorf("it needs 1 stairs up and %d down, not %d and %d", down, count[StairsUp], count[StairsDown])
	}
	for letter, thing := range f.Legend {
		n := 0
		if len(letter) == 1 {
			n = count[letter[0]]
		}
		switch {
		case len(letter) != 1 || tileNames[letter[0]] != "" || letter[0] == Unknown:
			return fmt.Errorf("%q can't be in the legend, because it isn't a letter of its own", letter)
		case n == 0:
			return fmt.Errorf("%q is in the legend, but not on the map", letter)
		case thing.kinds() != 1:
			return fmt.Errorf("%q should be either items, gear, or enemies", letter)
		case len(thing.Enemies) > 0 && len(thing.Enemies) != n:
			return fmt.Errorf("%q has %d enemies, but is on the map %d times", letter, len(thing.Enemies), n)
		}
	}
	return nil
}

func (t Thing) kinds() int {
	n := 0
	for _, has := range []bool{len(t.Items) > 0, t.Gear != nil, len(t.Enemies) > 0} {
		if has {
			n++
		}
	}
	return n
}

// enterDungeon makes everything on the maps real, and puts you on the stairs.
func (r *Run) enterDungeon(k DungeonKind) {
	r.Dungeon = &Dungeon{}
	for _, kind := range k.Floors {
		f := Floor{Name: kind.Name, Map: slices.Clone(kind.Map)}
		packs := map[string]int{} // where each letter's pack is in the list
		for _, p := range f.Map.points() {
			letter := string(f.Map.At(p))
			thing, ok := kind.Legend[letter]
			if !ok {
				continue
			}
			f.Map.set(p, Ground)
			for _, card := range r.newCards(thing.Items) {
				f.Items = append(f.Items, Lying{At: p, Card: card})
			}
			if thing.Gear != nil {
				g := r.newGear(*thing.Gear)
				f.Items = append(f.Items, Lying{At: p, Gear: &g})
			}
			if len(thing.Enemies) == 0 {
				continue
			}
			i, met := packs[letter]
			if !met {
				i = len(f.Packs)
				packs[letter] = i
				f.Packs = append(f.Packs, r.newPack(thing))
			}
			f.Packs[i].At = append(f.Packs[i].At, p)
		}
		f.Known = slices.Repeat(Map{strings.Repeat(" ", f.Map.width())}, len(f.Map))
		r.Dungeon.Floors = append(r.Dungeon.Floors, f)
	}
	r.arrive(StairsUp)
}

func (d *Dungeon) clone() *Dungeon {
	if d == nil {
		return nil
	}
	c := *d
	c.Floors = slices.Clone(d.Floors)
	for i, f := range c.Floors {
		c.Floors[i].Map, c.Floors[i].Known = slices.Clone(f.Map), slices.Clone(f.Known)
		c.Floors[i].Items, c.Floors[i].Packs = slices.Clone(f.Items), slices.Clone(f.Packs)
		for j := range f.Packs {
			c.Floors[i].Packs[j].At = slices.Clone(f.Packs[j].At)
		}
		for j, l := range f.Items {
			if l.Gear != nil {
				g := l.Gear.clone()
				c.Floors[i].Items[j].Gear = &g
			}
		}
	}
	if d.Keeper != nil {
		keeper := *d.Keeper
		c.Keeper = &keeper
	}
	return &c
}

// Floor is the one you're on.
func (d *Dungeon) Floor() *Floor { return &d.Floors[d.Depth] }

// Here is what you could pick up where you're standing.
func (d *Dungeon) Here() []Card {
	var cards []Card
	for _, l := range d.Floor().Items {
		if l.At == d.At && l.Gear == nil {
			cards = append(cards, l.Card)
		}
	}
	return cards
}

// GearHere is what you could use instead of what you have, where you're standing.
func (d *Dungeon) GearHere() []Gear {
	var gear []Gear
	for _, l := range d.Floor().Items {
		if l.At == d.At && l.Gear != nil {
			gear = append(gear, *l.Gear)
		}
	}
	return gear
}

// passable says whether you could step onto a kind of tile now.
func (r *Run) passable(tile byte) bool {
	return walkable(tile) || needs[tile] != "" && r.Has(needs[tile])
}

// allPassable answers the same question for a whole map at once, because looking
// through everything you carry for each tile would be slow.
func (r *Run) allPassable() func(tile byte) bool {
	opens := map[byte]bool{}
	for tile := range needs {
		opens[tile] = r.passable(tile)
	}
	return func(tile byte) bool { return walkable(tile) || opens[tile] }
}

// CanSee says whether you can see a tile right now, instead of remembering it.
func (r *Run) CanSee(p Point) bool {
	return r.visible != nil && r.visible[r.Dungeon.Floor().Map.index(p)]
}

// checkExploring says why something you do in a dungeon isn't allowed.
func (r *Run) checkExploring(c Command) error {
	if r.Dungeon == nil {
		return ErrNotExploring
	}
	here := r.Dungeon.Floor().Map.At(r.Dungeon.At)
	switch c.Kind {
	case Step, BashDoor:
		if !slices.Contains(Directions, c.Dir) {
			return fmt.Errorf("there's no direction called %q", c.Dir)
		}
		tile := r.Dungeon.Floor().Map.At(c.Dir.From(r.Dungeon.At))
		switch {
		case c.Kind == BashDoor && tile == IronDoor && !r.passable(tile):
			return nil
		case c.Kind == BashDoor:
			return ErrNotLocked
		case r.passable(tile):
			return nil
		case tile == IronDoor:
			return ErrLocked
		case tile == Brazier:
			return ErrBrazier
		}
		return ErrWall // a fake one gives itself away to nobody
	case PickUp:
		if indexOf(r.Dungeon.Here(), c.Item) < 0 {
			return ErrNotHere
		}
	case Wear:
		if !slices.ContainsFunc(r.Dungeon.GearHere(), func(g Gear) bool { return g.ID == c.Gear }) {
			return ErrNoGearHere
		}
	case PutDown:
		if r.pileWith(c.Item) == nil {
			return ErrNoItem
		}
	case Pray:
		if here != Shrine {
			return ErrNoShrine
		}
		if r.Dungeon.Keeper != nil {
			return ErrShrineHunted
		}
	case UseStairs:
		if here != StairsUp && here != StairsDown {
			return ErrNoStairs
		}
	}
	return nil
}

// exploring lists everything you might try from here, allowed or not.
func (r *Run) exploring() []Command {
	if r.Dungeon == nil {
		return nil
	}
	all := []Command{{Kind: Wait}, {Kind: Pray}, {Kind: UseStairs}}
	for _, d := range Directions {
		all = append(all, Command{Kind: Step, Dir: d}, Command{Kind: BashDoor, Dir: d})
	}
	for _, card := range r.Dungeon.Here() {
		all = append(all, Command{Kind: PickUp, Item: card.ID})
	}
	for _, g := range r.Dungeon.GearHere() {
		all = append(all, Command{Kind: Wear, Gear: g.ID})
	}
	for _, card := range slices.Concat(r.Baggage, r.Pack, r.Belt) {
		all = append(all, Command{Kind: PutDown, Item: card.ID})
	}
	return all
}

// explore does what checkExploring allowed.
func (r *Run) explore(c Command) {
	d, f := r.Dungeon, r.Dungeon.Floor()
	switch c.Kind {
	case Step:
		r.step(c.Dir.From(d.At))
		return
	case BashDoor:
		f.Map.set(c.Dir.From(d.At), OpenDoor)
		r.emit(Event{Kind: DoorBashed})
		r.rouse(bashEarshot)
		r.makeNoise(BashNoise)
	case PickUp:
		i := slices.IndexFunc(f.Items, func(l Lying) bool { return l.At == d.At && l.Card.ID == c.Item })
		card := f.Items[i].Card
		f.Items = slices.Delete(f.Items, i, i+1)
		r.emit(cardEvent(ItemPickedUp, card))
		r.changeLoad(func() {
			if card.Kind().Play == nil { // no use in a fight
				r.Baggage = append(r.Baggage, card)
			} else {
				r.Pack = append(r.Pack, card)
			}
		})
		if card.ID == Idol {
			r.rouse(relicEarshot)
			r.makeNoise(RelicNoise)
		}
	case Wear:
		r.wear(slices.IndexFunc(f.Items, func(l Lying) bool { return l.At == d.At && l.Gear != nil && l.Gear.ID == c.Gear }))
	case PutDown:
		pile := r.pileWith(c.Item)
		r.changeLoad(func() {
			card := takeOut(pile, indexOf(*pile, c.Item))
			f.Items = append(f.Items, Lying{At: d.At, Card: card, Seen: true, Visited: true})
			r.emit(cardEvent(ItemPutDown, card))
		})
	case Pray:
		f.Map.set(d.At, SpentShrine)
		calmed := min(ShrineQuiet, r.Attention)
		r.Attention -= calmed
		r.emit(Event{Kind: Prayed, Amount: calmed})
	case UseStairs:
		r.useStairs()
		return
	}
	r.checkHunt()
	r.look()
	r.pass(1)
}

// wear swaps something lying here with what you have in that slot, which stays
// behind with everything you taught it.
func (r *Run) wear(i int) {
	f := r.Dungeon.Floor()
	found := *f.Items[i].Gear
	e := Event{Kind: GearWorn, Name: found.Name()}
	if w := slices.IndexFunc(r.Worn, func(g Gear) bool { return g.Slot == found.Slot }); w >= 0 {
		left := r.Worn[w]
		e.Text = left.Name()
		r.Worn[w], f.Items[i].Gear = found, &left
	} else {
		r.Worn, f.Items = append(r.Worn, found), slices.Delete(f.Items, i, i+1)
	}
	r.emit(e)
}

// step moves you, or attacks whoever's in the way.
func (r *Run) step(to Point) {
	d, f := r.Dungeon, r.Dungeon.Floor()
	if i := f.packAt(to); i >= 0 {
		r.face(i)
		return
	}
	// These stay open for good, so losing what they needed can't trap you.
	switch f.Map.At(to) {
	case IronDoor:
		f.Map.set(to, OpenDoor)
		r.emit(Event{Kind: DoorUnlocked})
	case FakeWall:
		f.Map.set(to, Ground)
		r.emit(Event{Kind: WallFaded})
	}
	d.At = to
	var here []string
	for i, l := range f.Items {
		if l.At == to && !l.Visited {
			f.Items[i].Visited = true
			here = append(here, l.Name())
		}
	}
	r.look()
	if len(here) > 0 {
		r.emit(Event{Kind: ItemsHere, Name: listed(here)})
	}
	r.pass(1)
}

func (r *Run) useStairs() {
	d := r.Dungeon
	up := d.Floor().Map.At(d.At) == StairsUp
	if up && d.Depth == 0 {
		r.finish(Won)
		return
	}
	behind := 0
	if d.Keeper != nil {
		behind = 1 + r.KeeperSteps()
	}
	to := byte(StairsUp)
	if up {
		d.Depth--
		to = StairsDown
	} else {
		d.Depth++
	}
	r.arrive(to)
	if d.Keeper != nil {
		d.Keeper.At, d.Keeper.Behind = d.At, behind
	}
}

// arrive puts you on a floor's stairs, and into a fight if anyone's on them.
func (r *Run) arrive(stairs byte) {
	d := r.Dungeon
	d.At, _ = d.Floor().Map.Find(stairs)
	r.emit(Event{Kind: FloorEntered, Name: d.Floor().Name, Amount: d.Depth + 1})
	r.look()
	if i := d.Floor().packAt(d.At); i >= 0 {
		r.face(i)
	}
}

// look updates what you can see, and what you remember. It says what's new, so
// you know when to stop.
func (r *Run) look() {
	if r.Dungeon == nil || !r.Between() {
		return
	}
	d, f := r.Dungeon, r.Dungeon.Floor()
	seer := r.Has(needs[FakeWall])
	r.inLine = f.Map.sight(d.At, func(p Point) bool {
		tile := f.Map.At(p)
		return seeThrough(tile) || seer && tile == FakeWall
	})
	lit := f.lit()
	r.visible = make([]bool, len(r.inLine))
	for y, known := range f.Known {
		row := []byte(known)
		for x := range row {
			p := Point{x, y}
			i := f.Map.index(p)
			if !r.inLine[i] || !lit[i] && !d.At.within(LightRadius, p) {
				continue
			}
			r.visible[i] = true
			row[x] = f.Map.At(p)
			if row[x] == FakeWall && !seer {
				row[x] = Wall
			}
		}
		f.Known[y] = string(row)
	}
	for i, l := range f.Items {
		if !l.Seen && r.CanSee(l.At) {
			f.Items[i].Seen = true
			r.emit(Event{Kind: ItemSeen, Card: l.Card, Name: l.Name()})
		}
	}
	for i := range f.Packs {
		p := &f.Packs[i]
		seen := slices.ContainsFunc(p.At, r.CanSee)
		if seen && !p.Seen && p.Mood != Hunting && (p.Mood != Asleep || p.Last == nil) {
			r.emit(Event{Kind: PackSeen, Name: r.packName(*p), Text: string(p.Mood)})
		}
		p.Seen = seen
		if seen && p.Mood == Asleep {
			p.Last = slices.Clone(p.At)
		} else if seen || slices.ContainsFunc(p.Last, r.CanSee) {
			p.Last = nil
		}
	}
}

// lit is every tile near a brazier. You can see them from anywhere, if nothing's
// in the way.
func (f *Floor) lit() []bool {
	lit := make([]bool, len(f.Map)*f.Map.width())
	for _, p := range f.Map.points() {
		if f.Map.At(p) != Brazier {
			continue
		}
		for i, reaches := range f.Map.sight(p, func(q Point) bool { return p.within(brazierRadius, q) && seeThrough(f.Map.At(q)) }) {
			lit[i] = lit[i] || reaches && p.within(brazierRadius, Point{i % f.Map.width(), i / f.Map.width()})
		}
	}
	return lit
}

// Toward is the next step on the way to a tile, using only what you remember. It
// goes around anyone in the way, even if you only remember them being there. If it
// forgot them once they were out of sight, it could turn back and forth for ever.
// Stepping into an enemy you can see attacks it.
func (r *Run) Toward(to Point) (Direction, error) {
	if r.Dungeon == nil {
		return "", ErrNotExploring
	}
	f, known, passable := r.Dungeon.Floor(), r.Dungeon.Floor().Known, r.allPassable()
	far := known.distances(to, func(p Point) bool {
		return passable(known.At(p)) && !(r.CanSee(p) && f.packAt(p) >= 0) &&
			!slices.ContainsFunc(f.Packs, func(k Pack) bool { return slices.Contains(k.Last, p) })
	})
	d, ok := known.toward(r.Dungeon.At, far)
	if tile := known.At(to); !ok || !known.contains(to) || !passable(tile) && tile != IronDoor {
		return "", ErrNoWay
	}
	return d, nil
}

// Explore is the next step towards somewhere you haven't seen, or something you
// haven't stood on. It keeps away from anyone you've seen asleep, and won't choose for you
// while anyone awake is in sight.
func (r *Run) Explore() (Direction, error) {
	if r.Dungeon == nil {
		return "", ErrNotExploring
	}
	if r.inDanger() {
		return "", ErrNotSafe
	}
	d, f, passable := r.Dungeon, r.Dungeon.Floor(), r.allPassable()
	open := func(p Point) bool {
		return passable(f.Known.At(p)) && !slices.ContainsFunc(f.Packs, func(k Pack) bool {
			return slices.ContainsFunc(k.Last, func(q Point) bool { return p.steps(q) <= 1 })
		})
	}
	from := f.Known.distances(d.At, open)
	best, found := Point{}, false
	for _, p := range f.Known.points() {
		n := from[f.Known.index(p)]
		if n <= 0 || found && n >= from[f.Known.index(best)] {
			continue
		}
		if nextTo(p, func(q Point) bool { return f.Known.contains(q) && f.Known.At(q) == Unknown }) ||
			slices.ContainsFunc(f.Items, func(l Lying) bool { return l.At == p && l.Seen && !l.Visited }) {
			best, found = p, true
		}
	}
	if !found {
		return "", ErrExplored
	}
	way, _ := f.Known.toward(d.At, f.Known.distances(best, open))
	return way, nil
}

// Drawn is what you know of this floor, as text: you're the @, enemies you can
// see are capital letters, and items are !. The Keeper is always on it.
func (r *Run) Drawn() Map {
	d, f := r.Dungeon, r.Dungeon.Floor()
	m := slices.Clone(f.Known)
	for _, l := range f.Items {
		if l.Seen {
			m.set(l.At, '!')
		}
	}
	for _, p := range f.Packs {
		for i, at := range p.At {
			if r.CanSee(at) {
				m.set(at, r.fights[p.Fight-1][i].Name()[0])
			}
		}
	}
	if d.Keeper != nil && d.Keeper.Behind == 0 {
		m.set(d.Keeper.At, 'K')
	}
	m.set(d.At, '@')
	return m
}

func (r *Run) pileWith(id CardID) *[]Card {
	for _, pile := range []*[]Card{&r.Baggage, &r.Pack, &r.Belt} {
		if indexOf(*pile, id) >= 0 {
			return pile
		}
	}
	return nil
}

// changeLoad changes what you carry, and says which auras came or went with it.
func (r *Run) changeLoad(change func()) {
	before := r.outsideAuras()
	change()
	after := r.outsideAuras()
	missing := func(from, in []AuraOn, kind EventKind) {
		for _, a := range from {
			if !slices.ContainsFunc(in, func(b AuraOn) bool { return b.ID == a.ID }) {
				r.emit(Event{Kind: kind, Text: a.Name})
			}
		}
	}
	missing(before, after, AuraEnded)
	missing(after, before, AuraGained)
}

// FightsLeft says whether anyone's still waiting for you.
func (r *Run) FightsLeft() bool {
	if r.Delve != nil {
		return false // they're in the row, and noise doesn't bring any more
	}
	if r.Dungeon != nil {
		return slices.ContainsFunc(r.Dungeon.Floors, func(f Floor) bool { return len(f.Packs) > 0 })
	}
	return r.Number < r.Fights()
}

// newPack adds a fight to the run, for whoever's waiting.
func (r *Run) newPack(t Thing) Pack {
	enemies := slices.Clone(t.Enemies)
	for i, e := range enemies {
		enemies[i].Health = cmp.Or(e.Health, e.kind().health)
	}
	r.fights = append(r.fights, enemies)
	p := Pack{Fight: len(r.fights), Mood: Wandering}
	if t.Asleep {
		p.Mood = Asleep
	}
	return p
}
