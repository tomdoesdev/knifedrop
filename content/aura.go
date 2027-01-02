package content

import (
	"cmp"
	"fmt"
	"slices"
)

// An Aura is something a character has for a while. It decides how long it
// lasts and what getting more of it does. Its effects say what happens.
type Aura struct {
	Name, Text    string
	Turns         int    // without any, it lasts the fight or until something below ends it
	Ends          string // after the next attack on its owner, their next attack, or its giver's death
	Fades         string // when it loses stacks
	Again         string // what getting it again does
	Most          int    // the most stacks, or no limit
	Hidden        bool   // players only see what it changes
	Harmful, Kept bool   // something to be rid of, and something that nothing can remove
	Tags          []string
	Effects       []Effect
}

// MaxStacks keeps something that doubles itself from growing for ever.
const MaxStacks, MaxTurns = 999, 999

// Limit is the most stacks that someone can have.
func (a Aura) Limit() int { return cmp.Or(a.Most, MaxStacks) }

// Fit is how many stacks arrive. Without a number, it's one.
func (a Aura) Fit(stacks int) int { return min(max(1, stacks), a.Limit()) }

// A Choice is one value of a field that only takes a few.
type Choice struct{ Name, Label string }

// An empty name is what happens when the author leaves the field out.
var choices = map[string][]Choice{
	"ends": {
		{"hit", "The next attack on its owner"},
		{"attack", "Its owner’s next attack"},
		{"giver", "The enemy that gave it dies"},
	},
	"fades": {
		{"turn", "One stack each turn"},
		{"effect", "One stack each time its effect happens"},
		{"amount", "As many stacks as the amount of its effect, or what it really changed in a hit"},
	},
	"again": {
		{"", "Add stacks and restart its time"},
		{"restart", "Restart its time only"},
		{"extend", "Add more time"},
		{"apart", "Add stacks that keep their own time"},
	},
	"limit": {
		{"card", "Once for each card you play"},
		{"turn", "Once a turn, until your next turn starts"},
		{"fight", "Once a fight. On an aura, once for as long as it lasts"},
	},
	"on": {
		{"self", "Whoever has the effect, the same as leaving it out"},
		{"player", "The player"},
		{"target", "The other side: the enemy you hit, or whoever hit you"},
		{"any", "Any enemy"},
		{"all", "Every enemy"},
	},
}

// Choices lists the values that the loader accepts for a field, by its key.
func Choices() map[string][]Choice {
	out := map[string][]Choice{}
	for key, list := range choices {
		out[key] = slices.Clone(list)
	}
	return out
}

func (v *checks) choice(at, field, value string) {
	ok := value == "" || slices.ContainsFunc(choices[field], func(c Choice) bool { return c.Name == value })
	v.want(ok, at, fmt.Sprintf("unknown value for %s: %s", field, value))
}

func (p *Pack) tagged(tag string) bool {
	for _, a := range p.Auras {
		if slices.Contains(a.Tags, tag) {
			return true
		}
	}
	return false
}

func (p *Pack) auras(v *checks) {
	for id, a := range named("auras", p.Auras) {
		v.want(min(a.Turns, a.Most) >= 0 && a.Turns <= MaxTurns && a.Most <= MaxStacks, id, "need a possible number of turns and stacks")
		v.want(a.Hidden || a.Name != "" && p.speaks(a), id, "players can see this aura, so it needs a name and either effects or text")
		v.choice(id, "ends", a.Ends)
		v.choice(id, "fades", a.Fades)
		v.choice(id, "again", a.Again)
		a.never(v, id)
		v.want(a.Fades != "amount" || p.counts(a), id, "none of its effects has an amount, so use effect for fades")
		p.validateEffects(v, id, holder{kind: "aura", words: a.Hidden || a.Text != ""}, a.Effects)
	}
}

// Speaks says if players would read anything about an aura.
func (p *Pack) speaks(a Aura) bool {
	return a.Text != "" || slices.ContainsFunc(a.Effects, func(e Effect) bool { return !p.Silent(e) })
}

// Counts says if an aura could ever use up stacks by the amount it does.
func (p *Pack) counts(a Aura) bool {
	return slices.ContainsFunc(a.Effects, func(e Effect) bool {
		act := ActionOf(p.Meaning(e).Op)
		return act.Side != "enemy" || !act.Bare
	})
}

// Silent is an effect that says nothing, because it gives or removes a
// hidden aura and the author added no words.
func (p *Pack) Silent(e Effect) bool {
	e = p.Meaning(e)
	return e.Text == "" && p.Auras[e.Aura].Hidden
}

// Says is false if players would see nothing about any of these.
func (p *Pack) says(effects []Effect) bool {
	return slices.ContainsFunc(effects, func(e Effect) bool { return !p.Silent(e) })
}

// Never finds a setting that waits for something this aura rules out, or
// that says something twice.
func (a Aura) never(v *checks, id string) {
	for i, tag := range a.Tags {
		v.want(tag != "" && slices.Index(a.Tags, tag) == i, id, "write each tag once")
	}
	v.want(a.Fades == "" || a.Fades == "turn" || len(a.Effects) > 0, id, "without effects, it can only fade each turn")
	waits := func(when string) bool {
		return slices.ContainsFunc(a.Effects, func(e Effect) bool { return e.When == when })
	}
	v.want(a.Again != "apart" || !waits("grown"), id, "stacks that are apart never grow, so use gained")
	v.want(!a.Kept || !waits("cured"), id, "nothing can cure an aura that is kept")
}
