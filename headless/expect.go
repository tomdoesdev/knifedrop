package headless

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Expect lists what should be true. Anything left out isn't checked.
// The order of cards in a pile doesn't matter.
type Expect struct {
	Outcome   sim.Outcome        `json:"outcome,omitempty"`
	Round     *int               `json:"round,omitempty"`
	Health    *int               `json:"health,omitempty"`
	Loses     *int               `json:"loses,omitempty"` // health, if you ended your turn now
	Dies      *bool              `json:"dies,omitempty"`  // if you ended your turn now
	Block     *int               `json:"block,omitempty"`
	Exertion  *int               `json:"exertion,omitempty"`
	Strains   *int               `json:"strains,omitempty"` // in your hand, draw pile, and discard pile
	Winded    *bool              `json:"winded,omitempty"`
	Auras     map[sim.AuraID]int `json:"auras,omitempty"`   // all of yours, with their stacks
	Blocked   *int               `json:"blocked,omitempty"` // pips
	Attention *int               `json:"attention,omitempty"`
	Quick     *bool              `json:"quick,omitempty"`    // whether you still have your quick action
	Pack      []sim.CardID       `json:"pack,omitempty"`     // combat items that aren't in your deck or on your belt
	Rummaged  []sim.CardID       `json:"rummaged,omitempty"` // the ones you're choosing from
	Belt      []sim.CardID       `json:"belt,omitempty"`
	Baggage   []sim.CardID       `json:"baggage,omitempty"`
	Dropped   []sim.CardID       `json:"dropped,omitempty"`
	Hand      []sim.CardID       `json:"hand,omitempty"`
	Aside     []sim.CardID       `json:"aside,omitempty"` // joins your hand next turn
	Draw      []sim.CardID       `json:"draw,omitempty"`
	Discard   []sim.CardID       `json:"discard,omitempty"`
	Graveyard []sim.CardID       `json:"graveyard,omitempty"`
	Enemies   []ExpectEnemy      `json:"enemies,omitempty"` // every living enemy
	Run       *ExpectRun         `json:"run,omitempty"`
	Said      []string           `json:"said,omitempty"`  // part of each thing the last command told you, in order. There can be others
	Quiet     bool               `json:"quiet,omitempty"` // it told you nothing
}

// ExpectRun checks what carries over from one fight to the next.
type ExpectRun struct {
	Outcome   sim.Outcome  `json:"outcome,omitempty"`
	Fight     *int         `json:"fight,omitempty"`
	Between   *bool        `json:"between,omitempty"` // whether you're between fights
	Health    *int         `json:"health,omitempty"`
	MaxHealth *int         `json:"max_health,omitempty"`
	Strains   *int         `json:"strains,omitempty"`
	Added     []sim.CardID `json:"added,omitempty"` // what's in your deck that isn't on your gear, between fights
	Offer     []sim.CardID `json:"offer,omitempty"` // techniques you could learn
	Gear      []GearSetup  `json:"gear,omitempty"`  // some of what you're wearing, and its cards
	Attention *int         `json:"attention,omitempty"`
	Ambush    *int         `json:"ambush,omitempty"` // extra enemies in the next fight
	Idol      *bool        `json:"idol,omitempty"`   // whether you can take it now
	Pack      []sim.CardID `json:"pack,omitempty"`
	Belt      []sim.CardID `json:"belt,omitempty"`
	Baggage   []sim.CardID `json:"baggage,omitempty"`

	Auras map[sim.AuraID]int `json:"auras,omitempty"` // all of yours, in a fight or not

	Depth  *int         `json:"depth,omitempty"`  // which floor you're on, from 1
	Map    sim.Map      `json:"map,omitempty"`    // all you know of the floor. You're @, items are !, the Keeper is K, and enemies are capitals
	Ground []sim.CardID `json:"ground,omitempty"` // what you're standing on
	Found  []GearSetup  `json:"found,omitempty"`  // gear you're standing on, and its cards
	Packs  []sim.Mood   `json:"packs,omitempty"`  // what every pack on the floor is doing, even if you can't see it
	Hunted *bool        `json:"hunted,omitempty"`

	// These are what the player is shown.
	At        *sim.Point        `json:"at,omitempty"`
	Choices   map[string]string `json:"choices,omitempty"` // everything you can do between fights except walk, with part of what it says it costs
	Sees      []ExpectPack      `json:"sees,omitempty"`    // every pack you can see or remember
	Items     []string          `json:"items,omitempty"`   // everything you know is lying on this floor
	Keeper    *ExpectKeeper     `json:"keeper,omitempty"`
	Weight    *int              `json:"weight,omitempty"`
	NextLevel *int              `json:"next_level,omitempty"` // the attention that makes things worse
	Ending    string            `json:"ending,omitempty"`     // part of how the run went
	Hides     []string          `json:"hides,omitempty"`      // words that mustn't be anywhere in what you're shown

	Delve *ExpectDelve `json:"delve,omitempty"`
}

// ExpectPack is some enemies, as you know them.
type ExpectPack struct {
	Who     []sim.EnemyID `json:"who"`
	Mood    sim.Mood      `json:"mood,omitempty"`
	Notices *int          `json:"notices,omitempty"` // how close you can get
	Memory  bool          `json:"memory,omitempty"`  // you can't see them now
}

type ExpectKeeper struct {
	Steps  *int `json:"steps,omitempty"`  // until he reaches you, if you stay where you are
	Rounds *int `json:"rounds,omitempty"` // the same, if you're fighting
	Behind *int `json:"behind,omitempty"` // turns until he's on this floor
}

type ExpectEnemy struct {
	At     sim.Square         `json:"at"`
	ID     sim.EnemyID        `json:"id,omitempty"`
	Health *int               `json:"health,omitempty"`
	Damage *int               `json:"damage,omitempty"` // what it plans to do next
	Plan   string             `json:"plan,omitempty"`   // part of how its plan is described
	Auras  map[sim.AuraID]int `json:"auras,omitempty"`  // all of them, with their stacks
}

// mismatches is everything that's wrong, not just the first thing.
type mismatches []error

func (m *mismatches) add(what string, got, want any) {
	*m = append(*m, fmt.Errorf("%s: got %v, want %v", what, got, want))
}

// same compares one value, if there's something to compare it with.
func same[T comparable](m *mismatches, what string, got T, want *T) {
	if want != nil && got != *want {
		m.add(what, got, *want)
	}
}

// unlessEmpty is for text that isn't checked if it's left out.
func unlessEmpty[T ~string](want T) *T {
	if want == "" {
		return nil
	}
	return &want
}

func (m *mismatches) pile(what string, cards []sim.Card, want []sim.CardID) {
	if want == nil {
		return
	}
	var got []sim.CardID
	for _, c := range cards {
		got = append(got, c.ID)
	}
	slices.Sort(got)
	want = slices.Sorted(slices.Values(want))
	if !slices.Equal(got, want) {
		m.add(what, got, want)
	}
}

// gear looks for each piece, and ignores any others.
func (m *mismatches) gear(what string, all []sim.Gear, want []GearSetup) {
	for _, g := range want {
		i := slices.IndexFunc(all, func(a sim.Gear) bool { return a.ID == g.ID })
		if i < 0 {
			m.add(what, "no "+g.ID, "one")
			continue
		}
		m.pile(g.ID, all[i].Cards, g.Cards)
	}
}

func (m *mismatches) auras(what string, on []sim.AuraOn, want map[sim.AuraID]int) {
	got := map[sim.AuraID]int{}
	for _, a := range on {
		got[a.ID] = a.Stacks
	}
	if want != nil && !maps.Equal(got, want) {
		m.add(what, got, want)
	}
}

func (want Expect) check(r *sim.Run, said []sim.Event) error {
	var m mismatches
	m.said(said, want)
	f := r.Fight
	same(&m, "outcome", f.Outcome, unlessEmpty(want.Outcome))
	same(&m, "round", f.Round, want.Round)
	same(&m, "health", f.Health, want.Health)
	loses, dies := f.IfYouStop()
	same(&m, "health you'd lose", loses, want.Loses)
	same(&m, "whether you'd die", dies, want.Dies)
	same(&m, "block", f.Block, want.Block)
	same(&m, "exertion", f.Exertion, want.Exertion)
	same(&m, "strains", f.Strains(), want.Strains)
	same(&m, "blocked", f.Blocked, want.Blocked)
	same(&m, "attention", f.Attention, want.Attention)
	same(&m, "winded", f.Winded, want.Winded)
	same(&m, "quick action", !f.QuickUsed, want.Quick)
	m.auras("your auras", f.Auras(sim.You), want.Auras)
	m.pile("pack", f.Bag, want.Pack)
	m.pile("rummaged", f.Found(), want.Rummaged)
	m.pile("belt", f.Belt, want.Belt)
	m.pile("baggage", f.Baggage, want.Baggage)
	m.pile("dropped", f.Dropped, want.Dropped)
	m.pile("hand", f.Hand, want.Hand)
	m.pile("aside", f.Aside, want.Aside)
	m.pile("draw", f.Draw, want.Draw)
	m.pile("discard", f.Discard, want.Discard)
	m.pile("graveyard", f.Graveyard, want.Graveyard)
	if want.Enemies != nil && len(f.Enemies) != len(want.Enemies) {
		m.add("living enemies", len(f.Enemies), len(want.Enemies))
	}
	for _, enemy := range want.Enemies {
		enemy.check(&m, f)
	}
	if want.Run != nil {
		want.Run.check(&m, r)
	}
	return errors.Join(m...)
}

func (want ExpectEnemy) check(m *mismatches, f *sim.Fight) {
	i := slices.IndexFunc(f.Enemies, func(e sim.Enemy) bool { return e.At == want.At })
	if i < 0 {
		*m = append(*m, fmt.Errorf("there's no enemy at %s", want.At))
		return
	}
	e, who := f.Enemies[i], fmt.Sprintf("enemy at %s", want.At)
	same(m, who, e.ID, unlessEmpty(want.ID))
	same(m, "health of the "+who, e.Health, want.Health)
	same(m, "planned damage of the "+who, f.PlannedDamage(e), want.Damage)
	m.auras("auras of the "+who, f.Auras(e.Subject()), want.Auras)
	if !strings.Contains(f.Plan(e), want.Plan) {
		m.add("plan of the "+who, f.Plan(e), want.Plan)
	}
}

func (want ExpectRun) check(m *mismatches, r *sim.Run) {
	same(m, "run outcome", r.Outcome, unlessEmpty(want.Outcome))
	same(m, "fight", r.Number, want.Fight)
	same(m, "between fights", r.Between(), want.Between)
	same(m, "run health", r.Health, want.Health)
	same(m, "run maximum health", r.MaxHealth(), want.MaxHealth)
	same(m, "strains", r.Strains(), want.Strains)
	m.pile("added", r.Added, want.Added)
	if want.Offer != nil && !slices.Equal(slices.Sorted(slices.Values(r.Offer)), slices.Sorted(slices.Values(want.Offer))) {
		m.add("offer", r.Offer, want.Offer)
	}
	m.gear("gear", r.Worn, want.Gear)
	same(m, "run attention", r.Attention, want.Attention)
	same(m, "next ambush", r.NextAmbush(), want.Ambush)
	same(m, "idol to take", r.IdolHere, want.Idol)
	m.pile("pack after a fight", r.Pack, want.Pack)
	m.pile("packed belt", r.Belt, want.Belt)
	m.pile("packed baggage", r.Baggage, want.Baggage)
	m.auras("your auras in the run", r.Auras(), want.Auras)
	want.shown(m, r)
	if want.Delve != nil {
		want.Delve.check(m, r)
	}
	if want.Depth == nil && want.Map == nil && want.Ground == nil && want.Found == nil && want.Packs == nil && want.Hunted == nil {
		return
	}
	if r.Dungeon == nil {
		*m = append(*m, errors.New("this run isn't in a dungeon"))
		return
	}
	depth, hunted := r.Dungeon.Depth+1, r.Dungeon.Keeper != nil
	same(m, "depth", depth, want.Depth)
	same(m, "hunted", hunted, want.Hunted)
	m.pile("ground", r.Dungeon.Here(), want.Ground)
	m.gear("found", r.Dungeon.GearHere(), want.Found)
	var packs []sim.Mood
	for _, p := range r.Dungeon.Floor().Packs {
		packs = append(packs, p.Mood)
	}
	if want.Packs != nil && !slices.Equal(packs, want.Packs) {
		m.add("packs", packs, want.Packs)
	}
	if got := r.Drawn(); want.Map != nil && !slices.Equal(got, want.Map) {
		*m = append(*m, fmt.Errorf("map: got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want.Map, "\n")))
	}
}
