package content

import (
	"cmp"
	"fmt"
	"slices"
)

// A Check decides if an effect can happen. All of its parts have to be true.
// On, Least, Most and None are about the aura or the tag.
type Check struct {
	On, Aura, Tag string
	Least, Most   int
	None          bool
	Mark          string // on a die that paid, or on the die that was rolled
	Ranks         []int  // where the enemy stands
}

// Held says if the check asks who has an aura.
func (c Check) Held() bool {
	return c.On != "" || c.Aura != "" || c.Tag != "" || c.Least != 0 || c.Most != 0 || c.None
}

func (c Check) Empty() bool { return !c.Held() && c.Mark == "" && len(c.Ranks) == 0 }

// Holds compares a number of stacks. "At most" includes none at all.
func (c Check) Holds(stacks int) bool {
	if c.None {
		return stacks == 0
	}
	least := c.Least
	if c.Most == 0 {
		least = max(1, least)
	}
	return stacks >= least && (c.Most == 0 || stacks <= c.Most)
}

// Matches says if an aura is one that the check is about.
func (c Check) Matches(p *Pack, key string) bool {
	return key == c.Aura || c.Tag != "" && slices.Contains(p.Auras[key].Tags, c.Tag)
}

func (c Check) validate(v *checks, at string, p *Pack) {
	if c.Mark != "" {
		refs(v, at, p.Marks, c.Mark)
	}
	for i, rank := range c.Ranks {
		v.want(rank >= 1 && rank <= MaxFoes && slices.Index(c.Ranks, rank) == i, at, fmt.Sprintf("write each rank once, from 1 to %d", MaxFoes))
	}
	if c.Held() {
		c.stacks(v, at, p)
	}
}

func (c Check) stacks(v *checks, at string, p *Pack) {
	v.choice(at, "on", c.On)
	v.want((c.Aura == "") != (c.Tag == ""), at, "check for an aura or a tag")
	if c.Aura != "" {
		refs(v, at, p.Auras, c.Aura)
	}
	v.want(c.Tag == "" || p.tagged(c.Tag), at, "no aura has the tag "+c.Tag)
	v.want(min(c.Least, c.Most) >= 0 && (c.Most == 0 || c.Least <= c.Most), at, "need a possible number of stacks")
	most := p.Auras[c.Aura].Most
	v.want(most == 0 || c.Least <= most, at, fmt.Sprintf("nobody can have more than %d of %s", most, c.Aura))
	v.want(!c.None || c.Least+c.Most == 0, at, "none can’t have a number too")
}

// Reachable finds a check that could never pass, because the moment has no
// target, no die or no enemy.
func (c Check) reachable(v *checks, at string, h holder, hook Hook) {
	aimed := h.foe() || hook.Aimed
	v.want(c.On != "target" || aimed, at, hook.Name+" has no target to check")
	v.want(c.Mark == "" || hook.Dice(h.kind), at, hook.Name+" has no die to check for a mark")
	// You can also lose health to an enemy, or to your own card aimed at one.
	v.want(len(c.Ranks) == 0 || aimed || h.kind == "aura" || hook.Enemy != "", at, hook.Name+" has no enemy to check for a rank")
}

// Pace checks how often an effect can happen.
func (e Effect) pace(v *checks, at string, h holder) {
	v.choice(at, "limit", e.Limit)
	v.want(e.Every == 0 || e.Every > 1, at, "every must be 2 or more")
	hook := HookOf(e.When)
	if hook.Once {
		v.want(e.Every == 0 && e.Limit == "", at, e.When+" only comes once, so it can’t use every or limit")
		return
	}
	v.want(!hook.Daily || e.Limit == "" || e.Limit == "fight", at, e.When+" only comes once a turn, so the only limit it can use is fight")
	card := hook.Dice(h.kind) || e.When == "grown"
	v.want(hook.Daily || e.Limit != "card" || card, at, e.When+" doesn’t come from a card, so use another limit")
}

// Possible finds effects that this card could never have.
func (c Card) possible(v *checks, id string) {
	for i, e := range c.Effects {
		c.allows(v, fmt.Sprintf("%s effect %d", id, i+1), e)
	}
}

func (c Card) allows(v *checks, at string, e Effect) {
	own := slices.Contains([]string{"played", "hit", "power"}, e.When) // at most once each time you play it
	v.want(!c.Once || e.Every == 0 || !own, at, "a card with once is only played once a fight, so it can’t use every")
	v.want(e.Only.Mark == "" || c.accepts(e.Only.Mark), at, "no die that pays for this card can show "+e.Only.Mark)
	apart := !slices.ContainsFunc(e.Only.Ranks, func(r int) bool { return slices.Contains(c.Ranks, r) })
	v.want(len(e.Only.Ranks) == 0 || len(c.Ranks) == 0 || e.When == "fallen" || !apart, at, "this card never reaches those ranks")
}

// Accepts says if a die with a mark could pay. The loader checks the cost
// itself elsewhere.
func (c Card) accepts(mark string) bool {
	cost, ok := ParseCost(c.Cost)
	return !ok || slices.ContainsFunc(cost.Sockets, func(s Socket) bool { return s.Mark == "" || s.Mark == mark })
}

// Near makes an item's effect stronger for each item of a kind that touches
// it in a grid. Without a kind, every item counts.
type Near struct {
	Kind string
	Add  int
}

func (n Near) validate(v *checks, at string, h holder, e Effect, p *Pack) {
	if n == (Near{}) {
		return
	}
	op := ActionOf(e.Op)
	v.want(h.kind == "gear", at, "only an item has neighbours, so nothing else can use near")
	v.want(n.Add > 0 && n.Add <= 999, at, "near needs a number to add, from 1 to 999")
	v.want(n.Kind == "" || p.kinds()[n.Kind], at, "no gear is the kind "+n.Kind)
	v.want(h.kind != "gear" || h.grid, at, "this item never goes in a grid, so nothing can touch it")
	v.want(e.Script == "" && op.sized(), at, "near needs an operation with an amount")
	v.want(!op.Bare || e.Amount > 0, at, e.Op+" needs an amount to use near")
}

// Sized says if a number can make the operation stronger.
func (a Action) sized() bool {
	if a.Kind == "modify" {
		return a.Fixed+a.Percent != 0
	}
	return !a.Bare || a.Side != "enemy"
}

// Grid says if any class has a grid that the item fits in.
func (p *Pack) grid(g Gear) bool {
	for _, h := range p.Classes {
		for _, key := range h.Containers {
			if c := p.Containers[key]; !c.Slot && c.holds(g) {
				return true
			}
		}
	}
	return false
}

func (p *Pack) kinds() map[string]bool {
	out := map[string]bool{}
	for _, g := range p.Gear {
		out[g.Kind] = true
	}
	return out
}

// Strength is an effect's amount with its neighbours.
func (e Effect) Strength(neighbours int) int { return e.With(e.Amount, neighbours) }

// With adds the neighbours to an amount, up to the most that an effect can do.
func (e Effect) With(amount, neighbours int) int {
	return min(amount+e.Near.Add*neighbours, max(amount, 999))
}

// Near counts the neighbours that an effect is about.
func (p *Pack) Near(e Effect, beside []string) (n int) {
	for _, key := range beside {
		if e.Near.Add > 0 && (e.Near.Kind == "" || p.Gear[key].Kind == e.Near.Kind) {
			n++
		}
	}
	return n
}

// Often is the number of times the moment has to come, and never less than one.
func (e Effect) Often() int { return cmp.Or(e.Every, 1) }
