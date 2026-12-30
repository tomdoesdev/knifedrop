package content

import (
	"errors"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// Pack is shared read-only by runs, previews and replays. Keys are authored
// names. Owned copies receive separate numeric identities at creation.
type Pack struct {
	Recipes    []Recipe
	Auras      map[string]Aura
	Classes    map[string]Class
	Cards      map[string]Card
	Dice       map[string]Die
	Marks      map[string]Mark
	Abilities  map[string]Ability
	Gear       map[string]Gear
	Scripts    map[string]Script
	Moves      map[string]Move
	Enemies    map[string]Enemy
	Encounters map[string]Encounter
	Rewards    map[string]Reward
	Rooms      map[string]Room
	Chapters   map[string]Chapter
	revision   string
}

func (p *Pack) Revision() string { return p.revision }

type Class struct {
	Name, Title, Art, Ability string
	Health                    int
	Deck, Dice                []string
}

type Die struct {
	Carvings []string
	Effects  []Effect
	Faces    []int
	Mark     string
}

type Mark struct{ Name string }
type Ability struct{ Name, Text, Action, Class string }
type Recipe struct{ Left, Right, Result string }
type Card struct {
	Aim                   bool // explicit target for a script whose request depends on the play
	Class                 string
	Delay                 int
	Interrupt, Dispel     bool
	Enchant               string
	Ranks, BonusRanks     []int
	RankBonus             int
	Effects               []Effect
	Name, Art, Cost, Mark string
	Damage, Block, Bonus  int
	Branches              []Branch
	// Reveal samples card definitions with replacement. Resolve ThenBlock
	// only after the chosen copy has joined this combat's hand.
	Reveal               []string
	ThenBlock, ExtraDice int
}

type Branch struct {
	Name, Cost    string
	Damage, Block int
}

type Gear struct {
	Name, Art, Text string
	Effects         []Effect
}
type Script struct{ proto *lua.FunctionProto }
type Request struct {
	Condition string
	Op        string
	Amount    int
}

type Move struct {
	Heal, Guard, Protection, Duration int
	Preventable, Removable, Releases  bool
	Summon                            string
	Name                              string
	Damage, Turns, Threshold          int
}

type Enemy struct {
	Effects   []Effect
	Name, Art string
	HP        int
	Moves     []string
}

type Encounter struct {
	Name, Reward string
	Team         []string
}

type Reward struct {
	Cards      map[string]string
	Coins      int
	Name, Gear string
	Upgrades   int
}

type Room struct {
	Outcomes                            []string
	MaxCost                             int
	Name, Kind, Text, Encounter, Reward string
	Price                               int
}
type Danger struct{ Enemy, Move string }
type Chapter struct {
	Danger           []Danger
	Name, Hall, Next string
	Phases           []Phase
}

type Phase struct {
	Cards, Opening          []string
	Limits                  map[string]int
	Variety, Swaps, Spacing int
}

// With selects a branch on one physical card without editing the definition.
func (c Card) With(branch int) Card {
	if branch == 0 {
		return c
	}
	b := c.Branches[branch-1]
	c.Name = b.Name
	if b.Cost != "" {
		c.Cost = b.Cost
	}
	if b.Block != 0 {
		c.Block = b.Block
	}
	if b.Damage != 0 {
		c.Damage = b.Damage
	}
	return c
}

// Validate references here so resolution never has to guess what an
// unknown name means. Collect independent failures for one editing pass.
type checks struct{ err []error }

func (c *checks) want(ok bool, where, detail string) {
	if !ok {
		c.err = append(c.err, fmt.Errorf("%s: %s", where, detail))
	}
}

func refs[T any](c *checks, where string, defs map[string]T, ids ...string) {
	for _, id := range ids {
		_, ok := defs[id]
		c.want(ok, where, "unknown reference "+id)
	}
}

func (p *Pack) validate() error {
	v := new(checks)
	v.want(len(p.Classes) > 0 && len(p.Chapters) > 0, "Core", "need a class and chapter")
	p.listeners(v)
	p.heroes(v)
	p.ownership(v)
	p.combat(v)
	p.exploration(v)
	return errors.Join(v.err...)
}

func (p *Pack) heroes(v *checks) {
	for id, h := range p.Classes {
		v.want(h.Name != "" && h.Health > 0 && h.Art != "", id, "missing name, health or art")
		v.want(len(h.Dice) == 4 && len(h.Deck) > 0, id, "need four dice and a deck")
		refs(v, id, p.Dice, h.Dice...)
		refs(v, id, p.Cards, h.Deck...)
		refs(v, id, p.Abilities, h.Ability)
	}
	for id, a := range p.Abilities {
		v.want(a.Action == "flip" || a.Action == "rotate", id, "unsupported die ability")
	}
	for id, d := range p.Dice {
		p.die(v, id, d)
	}
}

func (p *Pack) die(v *checks, id string, d Die) {
	v.want(len(d.Faces) == 6, id, "need six faces")
	for _, f := range d.Faces {
		v.want(f >= 1 && f <= 6, id, "face must show 1 to 6")
	}
	v.want(len(d.Carvings) == 0 || len(d.Carvings) == 6, id, "need six carving entries")
	for _, mark := range d.Carvings {
		if mark != "" {
			refs(v, id, p.Marks, mark)
		}
	}
	if d.Mark != "" {
		refs(v, id, p.Marks, d.Mark)
	}
}

func (p *Pack) combat(v *checks) {
	for id, c := range p.Cards {
		p.card(v, id, c)
	}
	for id, m := range p.Moves {
		p.move(v, id, m)
	}
	for id, e := range p.Enemies {
		v.want(e.HP > 0 && len(e.Moves) > 0 && e.Art != "", id, "need health, moves and art")
		refs(v, id, p.Moves, e.Moves...)
	}
}

// Preparation and the lifetime of a resolved effect have independent rules.
func (p *Pack) move(v *checks, id string, m Move) {
	v.want(m.Name != "" && m.Turns > 0 && m.Threshold >= 0, id, "invalid move")
	n := 0
	for _, active := range []bool{m.Damage > 0, m.Heal > 0, m.Guard > 0, m.Summon != ""} {
		if active {
			n++
		}
	}
	v.want(n == 1, id, "choose a strike, heal, guard or summon")
	v.want(min(m.Damage, m.Heal, m.Guard) >= 0, id, "negative move amount")
	if m.Summon != "" {
		refs(v, id, p.Enemies, m.Summon)
	}
	if m.Guard > 0 {
		v.want(m.Guard <= 6 && m.Protection > 0 && m.Protection < 100 && m.Duration > 0, id, "invalid guard target, protection or duration")
	}
}

func (p *Pack) card(v *checks, id string, c Card) {
	v.want(c.Delay >= 0, id, "negative delay")
	v.want(c.Name != "" && c.Art != "", id, "missing name or art")
	v.want(len(c.Branches) == 0 || len(c.Branches) == 2, id, "expected two upgrade branches")
	refs(v, id, p.Cards, c.Reveal...)
	if c.Mark != "" {
		refs(v, id, p.Marks, c.Mark)
	}
	for n := 0; n <= len(c.Branches); n++ {
		p.checkCost(v, id, c.With(n))
		c.With(n).check(v, id)
	}
}

func (c Card) check(v *checks, id string) {
	for _, rank := range append(slices.Clone(c.Ranks), c.BonusRanks...) {
		v.want(rank >= 1 && rank <= 6, id, "rank must be from 1 to 6")
	}
	v.want(c.Damage >= 0 && c.Block >= 0 && c.Bonus >= 0, id, "negative card amount")
	v.want(c.ExtraDice >= 0 && c.ExtraDice <= 4 && c.ThenBlock >= 0, id, "invalid extra dice or block")
}

func (p *Pack) exploration(v *checks) {
	p.rewards(v)
	p.roomsAndChapters(v)
}

func (p *Pack) rewards(v *checks) {
	for id, r := range p.Rewards {
		if r.Gear != "" {
			refs(v, id, p.Gear, r.Gear)
		}
		v.want(r.Upgrades >= 0, id, "negative upgrade reward")
	}
	for id, e := range p.Encounters {
		if e.Reward != "" {
			refs(v, id, p.Rewards, e.Reward)
		}
		v.want(len(e.Team) > 0 && len(e.Team) <= 6, id, "need one to six enemies")
		refs(v, id, p.Enemies, e.Team...)
	}
}

func (p *Pack) roomsAndChapters(v *checks) {
	for id, r := range p.Rooms {
		p.room(v, id, r)
	}
	for id, h := range p.Chapters {
		p.chapter(v, id, h)
	}
}

func (p *Pack) room(v *checks, id string, r Room) {
	switch r.Kind {
	case "boss", "fight":
		refs(v, id, p.Encounters, r.Encounter)
	case "mystery":
		p.mystery(v, id, r)
	case "bargain":
		refs(v, id, p.Rewards, r.Reward)
		v.want(r.MaxCost > 0, id, "need an alternative max health cost")
	case "event", "chest":
		refs(v, id, p.Rewards, r.Reward)
	case "camp", "portal", "smith":
	case "shop":
		refs(v, id, p.Rewards, r.Reward)
		v.want(r.Price >= 0, id, "negative price")
	default:
		v.want(false, id, "unknown room kind "+r.Kind)
	}
}

func (p *Pack) chapter(v *checks, id string, h Chapter) {
	if h.Next != "" {
		refs(v, id, p.Chapters, h.Next)
	}
	v.want(len(h.Phases) > 0, id, "no phases")
	for _, d := range h.Danger {
		refs(v, id, p.Enemies, d.Enemy)
		refs(v, id, p.Moves, d.Move)
	}
	for i, ph := range h.Phases {
		refs(v, id, p.Rooms, ph.Cards...)
		p.rules(v, id, ph, h)
		p.phase(v, fmt.Sprintf("%s phase %d", id, i+1), ph, i == len(h.Phases)-1)
	}
}

// A guaranteed Camp is constructed by opening the last phase with it.
// No sequence of swaps can then bypass the opportunity.
func (p *Pack) phase(v *checks, id string, ph Phase, last bool) {
	counts := map[string]int{}
	for _, card := range ph.Cards {
		counts[p.Rooms[card].Kind]++
	}
	v.want(len(ph.Opening) == 3, id, "need three opening kinds")
	if last {
		v.want(counts["boss"] == 1 && counts["portal"] == 0, id, "need a single boss")
		v.want(slices.Contains(ph.Opening, "camp"), id, "offer Camp before the boss")
	} else {
		v.want(counts["portal"] == 1 && counts["boss"] == 0, id, "need a single portal")
	}
	for _, kind := range ph.Opening {
		v.want(kind != "portal" && kind != "boss", id, "exit must start hidden")
		counts[kind]--
		v.want(counts[kind] >= 0, id, "impossible opening with "+kind)
	}
}
