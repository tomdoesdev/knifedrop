package content

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"knifedrop/internal/luafile"
)

// Pack is shared read-only by runs, previews and replays. Keys are authored
// names. Owned copies receive separate numeric identities at creation.
type Pack struct {
	Files      []string // the other files that the pack is in
	Rules      Rules
	Tools      map[string]Tool
	Belt       []string
	Recipes    []Recipe
	Effects    map[string]Shared
	Auras      map[string]Aura
	Classes    map[string]Class
	Cards      map[string]Card
	Dice       map[string]Die
	Marks      map[string]Mark
	Enchants   map[string]Enchant
	Bindings   map[string]Binding
	Abilities  map[string]Ability
	Gear       map[string]Gear
	Containers map[string]Container
	Scripts    map[string]Script
	Moves      map[string]Move
	Enemies    map[string]Enemy
	Encounters map[string]Encounter
	Rewards    map[string]Reward
	Rooms      map[string]Room
	Chapters   map[string]Chapter
	revision   string
	from       map[string]string // the file that each part is in, such as cards.jab
}

func (p *Pack) Revision() string { return p.revision }

type Class struct {
	Name, Title, Art, Ability string
	Health                    int
	Deck, Dice                []string
	Gear                      []string // starting equipment
	Containers                []string // where gear goes, best first. Without any, all gear works
	Inventory                 string   // the window that shows the containers
}

// Faces is how many every die has.
const Faces = 6

// Highest is the most that a die can show.
const Highest = 6

// A Die is one kind of die. Each die in a run copies the marks, the enchants
// and the binding, and keeps its own from then on. Its name and numbers always come from here.
type Die struct {
	Name     string
	Faces    []int
	Marks    []string // one for each face, or empty for none there
	Mark     string   // for each face that Marks leaves empty
	Enchants []string // as Marks
	Binding  string
}

// Plain is a die with every number, and nothing else on it.
func (d Die) plain() bool {
	for n := range Highest {
		if d.Showing(n+1) == 0 {
			return false
		}
	}
	return d.Mark+d.Binding+strings.Join(d.Marks, "")+strings.Join(d.Enchants, "") == ""
}

// Showing is the face with this number, counting from 1, or 0 for none.
func (d Die) Showing(n int) int { return slices.Index(d.Faces, n) + 1 }

type Mark struct{ Name string }

// An Enchant belongs to one face. It works when you spend the die with that
// face up, or while you hold it.
type Enchant struct {
	Name    string
	Holds   bool // you can keep the die for your next turn instead of rolling it
	Effects []Effect
}

// A Binding is one effect, or a few, for a whole die, whichever face is up.
type Binding struct {
	Name    string
	Effects []Effect
}

type Recipe struct{ Left, Right, Result string }
type Card struct {
	Aim                   bool // explicit target for a script whose request depends on the play
	Class                 string
	Delay                 int
	Interrupt, Dispel     bool
	Cover                 string
	Ranks, BonusRanks     []int
	RankBonus             int
	Effects               []Effect
	Name, Art, Cost, Mark string
	Damage, Block, Bonus  int
	Hits                  int      // one unless it says more
	To                    string   // enemies, for an attack on everyone it can reach
	Branches              []string // the two cards this one can become
	// Reveal samples card definitions with replacement. Resolve ThenBlock
	// only after the chosen copy has joined this combat's hand.
	Reveal               []string
	ThenBlock, ExtraDice int
	Stays                bool // in your hand when the turn ends
	Starts               bool // in your first hand of a fight
	Once                 bool // gone for the fight after you play it
}

type Gear struct {
	Name, Art string
	Kind      string
	Shape     []string // one cell when empty
	Effects   []Effect
	Cards     []string // join each fight while the item has a place
}
type Script = luafile.Script
type Request struct {
	Aura, Die, Op        string
	Amount, Turns, Place int
}

// Empty says that nothing would happen. An aura without a number is one
// stack, and removing one without a number removes it all.
func (r Request) Empty() bool {
	return r.Amount == 0 && !ActionOf(r.Op).Bare
}

type Enemy struct {
	Effects   []Effect
	Name, Art string
	HP        int
	Moves     []string
	Plans     []Plan
	Fixed     bool // nothing moves it or pushes past it
}

type Encounter struct {
	Name, Reward string
	Team         []string
}

type Reward struct {
	Cards      map[string][]string // up to three for each class, to keep one or none
	Coins      int
	Name, Gear string
	Upgrades   int
	Carving    // for a die that the player chooses
}

// A Carving goes on one of your dice and stays there. A mark or an enchant
// goes on one face, and a binding on the whole die.
type Carving struct{ Mark, Enchant, Binding string }

// OnFace says if you have to choose a face for it.
func (c Carving) OnFace() bool { return c.Mark != "" || c.Enchant != "" }

type Room struct {
	Outcomes                            []string
	MaxCost                             int
	Name, Kind, Text, Encounter, Reward string
	Price                               int
}

// A Change is what one step of threat does to every enemy of one kind. It can
// open with another move, start with an aura, or both.
type Change struct {
	Enemy, Move, Aura string
	Stacks            int
	Text              string // the words for it, which a hidden aura needs
}
type Chapter struct {
	Danger           [][]Change // one list for each step
	Name, Hall, Next string
	Phases           []Phase
}

type Phase struct {
	Cards, Opening          []string
	Limits                  map[string]int
	Variety, Swaps, Spacing int
}

// With turns one physical copy into the card its upgrade names. That card
// replaces every field, so an upgrade can also take something away.
func (p *Pack) With(c Card, branch int) Card {
	if branch == 0 {
		return c
	}
	return p.Cards[c.Branches[branch-1]]
}

// Validate references here so resolution never has to guess what an
// unknown name means. Collect independent failures for one editing pass.
type checks struct {
	wrong []string
	from  map[string]string
}

func (c *checks) want(ok bool, where, detail string) {
	if ok {
		return
	}
	if file := c.file(where); file != "" {
		where = file + ": " + where
	}
	c.wrong = append(c.wrong, where+": "+detail)
}

// File leaves words off the end, such as "effect 1", until it finds a name.
func (c *checks) file(where string) string {
	for end := len(where); end > 0; end = strings.LastIndex(where[:end], " ") {
		if file := c.from[where[:end]]; file != "" {
			return file
		}
	}
	return ""
}

// Err keeps the same order each time.
func (c *checks) err() error {
	if len(c.wrong) == 0 {
		return nil
	}
	slices.Sort(c.wrong)
	return errors.New(strings.Join(slices.Compact(c.wrong), "\n"))
}

func refs[T any](c *checks, where string, defs map[string]T, ids ...string) {
	for _, id := range ids {
		_, ok := defs[id]
		c.want(ok, where, "unknown reference "+id)
	}
}

// Named goes through a table, with where to find each definition. Two tables
// can use the same name.
func named[T any](table string, defs map[string]T) iter.Seq2[string, T] {
	return func(yield func(string, T) bool) {
		for name, def := range defs {
			if !yield(table+"."+name, def) {
				return
			}
		}
	}
}

func (p *Pack) validate() error {
	v := &checks{from: p.from}
	v.want(len(p.Classes) > 0 && len(p.Chapters) > 0, "Core", "need a class and chapter")
	p.Rules.validate(v)
	p.listeners(v)
	p.heroes(v)
	p.ownership(v)
	p.combat(v)
	p.exploration(v)
	p.containers(v)
	return v.err()
}

func (p *Pack) heroes(v *checks) {
	for id, h := range named("classes", p.Classes) {
		v.want(h.Name != "" && h.Title != "" && h.Health > 0 && h.Art != "", id, "need a name, title, health and art")
		v.want(len(h.Dice) == 4 && len(h.Deck) > 0, id, "need four dice and a deck")
		refs(v, id, p.Dice, h.Dice...)
		refs(v, id, p.Cards, h.Deck...)
		refs(v, id, p.Abilities, h.Ability)
	}
	for id, a := range p.Abilities {
		a.validate(v, "abilities."+id, p)
		p.Abilities[id] = a
	}
	for id, d := range named("dice", p.Dice) {
		p.die(v, id, d)
	}
}

func (p *Pack) die(v *checks, id string, d Die) {
	v.want(d.Name != "", id, "need a name, so that players can tell it from other dice")
	v.want(len(d.Faces) == Faces, id, "need six faces")
	for _, f := range d.Faces {
		v.want(f >= 1 && f <= Highest, id, "face must show 1 to 6")
	}
	onFaces(v, id, "marks", p.Marks, d.Marks)
	onFaces(v, id, "enchants", p.Enchants, d.Enchants)
	maybe(v, id+" mark", p.Marks, d.Mark)
	maybe(v, id+" binding", p.Bindings, d.Binding)
}

// OnFaces checks a list with a place for each face. Some can be empty.
func onFaces[T any](v *checks, id, what string, defs map[string]T, list []string) {
	v.want(len(list) == 0 || len(list) == Faces, id, "need six "+what+", one for each face")
	for _, key := range list {
		maybe(v, id+" "+what, defs, key)
	}
}

// Maybe checks a name that can be left out.
func maybe[T any](v *checks, where string, defs map[string]T, key string) {
	if key != "" {
		refs(v, where, defs, key)
	}
}

func (p *Pack) combat(v *checks) {
	for id, m := range named("marks", p.Marks) {
		v.want(m.Name != "", id, "need a name, because players read it")
	}
	for id, c := range named("cards", p.Cards) {
		p.card(v, id, c)
	}
	for id, m := range named("moves", p.Moves) {
		p.move(v, id, m)
	}
	for id, e := range named("enemies", p.Enemies) {
		v.want(e.Name != "" && e.HP > 0 && len(e.Moves) > 0 && e.Art != "", id, "need a name, health, moves and art")
		refs(v, id, p.Moves, e.Moves...)
		for i, x := range e.Plans {
			at := fmt.Sprintf("%s plan %d", id, i+1)
			p.plan(v, at, x)
			x.possible(v, at, e.HP, e.Plans[i+1:])
		}
	}
}

func (p *Pack) card(v *checks, id string, c Card) {
	v.want(c.Delay >= 0, id, "negative delay")
	v.want(c.Name != "" && c.Art != "", id, "missing name or art")
	v.want(len(c.Branches) == 0 || len(c.Branches) == 2 && c.Branches[0] != c.Branches[1], id, "expected two different upgrades")
	refs(v, id, p.Cards, c.Reveal...)
	maybe(v, id, p.Marks, c.Mark)
	for _, upgrade := range c.Branches {
		p.upgrade(v, id, c.Class, upgrade)
	}
	p.checkCost(v, id, c)
	c.check(v, id)
	c.extras(v, id)
	p.sweep(v, id, c)
	v.want(len(c.Ranks) == 0 || p.Targeted(c) || c.Sweeps(), id, "a card that needs no enemy can’t use ranks")
}

// An upgrade is final, and never moves a copy to another class. It is a card
// like any other, so its own fields are checked under its own name.
func (p *Pack) upgrade(v *checks, id, class, key string) {
	refs(v, id, p.Cards, key)
	c, ok := p.Cards[key]
	if !ok {
		return
	}
	v.want(c.Class == class, id, "an upgrade must be in the same class")
	v.want(len(c.Branches) == 0, id, key+" can't be upgraded again")
}

func (c Card) check(v *checks, id string) {
	for _, rank := range append(slices.Clone(c.Ranks), c.BonusRanks...) {
		v.want(rank >= 1 && rank <= MaxFoes, id, fmt.Sprintf("rank must be from 1 to %d", MaxFoes))
	}
	v.want(min(c.Damage, c.Block, c.Bonus, c.RankBonus) >= 0, id, "negative card amount")
	v.want(c.ExtraDice >= 0 && c.ExtraDice <= 4 && c.ThenBlock >= 0, id, "invalid extra dice or block")
}

// Extras finds a bonus that nobody could ever get, and one that would make the
// card promise something it can't do.
func (c Card) extras(v *checks, id string) {
	v.want((c.Mark == "") == (c.Bonus == 0), id, "mark and bonus need each other")
	v.want(c.Bonus == 0 || c.Attacks(), id, "a bonus adds to damage, and this card has none")
	v.want(c.Mark == "" || c.accepts(c.Mark), id, "no die that pays for this card can show "+c.Mark)
	v.want((c.RankBonus == 0) == (len(c.BonusRanks) == 0), id, "rankbonus and bonusranks need each other")
	for _, rank := range c.BonusRanks {
		v.want(c.Reaches(rank), id, fmt.Sprintf("this card never reaches rank %d for its bonus", rank))
	}
	v.want(c.ThenBlock == 0 || len(c.Reveal) > 0, id, "thenblock comes after reveal, so it needs one")
}

// Sweep checks an attack on everyone. Nobody is chosen, so nothing on the card
// can be about the one that was.
func (p *Pack) sweep(v *checks, id string, c Card) {
	v.want(c.Hits == 0 || c.Attacks() && c.Hits > 1 && c.Hits <= MaxHits, id, fmt.Sprintf("hits needs damage, and a number from 2 to %d", MaxHits))
	v.want(c.To == "" || c.To == "enemies" && c.Attacks(), id, "to is only for an attack on all of the enemies")
	if !c.Sweeps() {
		return
	}
	v.want(c.Delay == 0 && !c.Interrupt && !c.Dispel && !c.Aim, id, "this card attacks everyone, so use effects with to for delay, interrupt and dispel, and leave out aim")
	for i, e := range c.Effects {
		v.want(!p.aims(e), fmt.Sprintf("%s effect %d", id, i+1), "this card attacks everyone, so say who this reaches with to, or use hit")
	}
}

// Reaches checks the card's rank restriction before targeting or sweeping.
// A card can reach a rank for its effects even if it deals no damage there.
func (c Card) Reaches(rank int) bool {
	return len(c.Ranks) == 0 || slices.Contains(c.Ranks, rank)
}

// Sweeps says if the card attacks everyone that it can reach.
func (c Card) Sweeps() bool { return c.To == "enemies" }

// Strikes is how many hits it has, and none if it isn't an attack.
func (c Card) Strikes() int { return strikes(c.Attacks(), c.Hits) }

// Attacks says if the card ever hits anything.
func (c Card) Attacks() bool { return c.Damage+c.RankBonus > 0 }

func (p *Pack) exploration(v *checks) {
	p.tools(v)
	p.rewards(v)
	p.roomsAndChapters(v)
}

func (p *Pack) rewards(v *checks) {
	for id, r := range named("rewards", p.Rewards) {
		v.want(r.Name != "", id, "need a name, because players read it")
		maybe(v, id, p.Gear, r.Gear)
		v.want(r.Upgrades >= 0, id, "negative upgrade reward")
		p.carving(v, id, r.Carving)
	}
	for id, e := range named("encounters", p.Encounters) {
		v.want(e.Name != "", id, "need a name, because players read it")
		maybe(v, id, p.Rewards, e.Reward)
		v.want(len(e.Team) > 0 && len(e.Team) <= MaxFoes, id, fmt.Sprintf("need 1 to %d enemies", MaxFoes))
		refs(v, id, p.Enemies, e.Team...)
	}
}

// Carving checks what a reward puts on a die. The player places one thing.
func (p *Pack) carving(v *checks, id string, c Carving) {
	maybe(v, id+" mark", p.Marks, c.Mark)
	maybe(v, id+" enchant", p.Enchants, c.Enchant)
	maybe(v, id+" binding", p.Bindings, c.Binding)
	n := 0
	for _, key := range []string{c.Mark, c.Enchant, c.Binding} {
		if key != "" {
			n++
		}
	}
	v.want(n <= 1, id, "give a mark, an enchant or a binding, and not more than one of them")
}

func (p *Pack) roomsAndChapters(v *checks) {
	for id, r := range named("rooms", p.Rooms) {
		p.room(v, id, r)
	}
	for id, h := range named("chapters", p.Chapters) {
		p.chapter(v, id, h)
	}
}

func (p *Pack) chapter(v *checks, id string, h Chapter) {
	maybe(v, id, p.Chapters, h.Next)
	v.want(h.Name != "", id, "need a name, because players read it")
	v.want(len(h.Phases) > 0, id, "no phases")
	for i, step := range h.Danger {
		p.threat(v, fmt.Sprintf("%s danger %d", id, i+1), step)
	}
	for i, ph := range h.Phases {
		refs(v, id, p.Rooms, ph.Cards...)
		p.rules(v, id, ph, h)
		p.phase(v, fmt.Sprintf("%s phase %d", id, i+1), ph, i == len(h.Phases)-1)
	}
}

func (p *Pack) threat(v *checks, at string, step []Change) {
	v.want(len(step) > 0, at, "need something that changes")
	for i, c := range step {
		p.change(v, at, c)
		twice := slices.ContainsFunc(step[:i], func(x Change) bool {
			return x.Enemy == c.Enemy && (x.Move != "" && c.Move != "" || x.Aura != "" && x.Aura == c.Aura)
		})
		v.want(!twice, at, c.Enemy+" can only have one first move, and each aura once")
	}
}

func (p *Pack) change(v *checks, at string, c Change) {
	if c.Enemy == "" {
		v.want(false, at, "name an enemy")
		return
	}
	refs(v, at, p.Enemies, c.Enemy)
	v.want(c.Move != "" || c.Aura != "", at, "need a move or an aura")
	maybe(v, at, p.Moves, c.Move)
	maybe(v, at, p.Auras, c.Aura)
	v.want(!p.Auras[c.Aura].Hidden || c.Text != "", at, "a hidden aura needs text here")
	v.want(c.Aura != "" || c.Stacks == 0 && c.Text == "", at, "stacks and text need an aura")
	v.want(c.Stacks >= 0, at, "negative stacks")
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
	p.dealt(v, id, ph)
	for _, kind := range ph.Opening {
		v.want(!KindOf(kind).Exit, id, "exit must start hidden")
		counts[kind]--
		v.want(counts[kind] >= 0, id, "impossible opening with "+kind)
	}
}
