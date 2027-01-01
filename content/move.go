package content

import (
	"cmp"
	"fmt"
	"slices"
)

// A deed is one attack, guard or summon. A whole move can be just that, and so
// can one part of a longer one.
type deed struct {
	Damage, Hits                int // one hit unless it says more
	Guard, Protection, Duration int
	Removable                   bool
	Summon                      string
}

// A Move is what an enemy prepares and then does. Nothing stops part of it.
// Players see all of it coming, and either stop it all or none of it.
type Move struct {
	deed
	Name                          string
	Turns, Threshold              int
	Preventable, Steady, Releases bool // an interrupt stops it, nothing delays it, breaking it ends a guard
	Parts                         []Part
}

// A Part is a deed or an effect. The move says when an effect happens, so it
// needs nothing else from the author.
type Part struct {
	deed
	Effect, To, Script, Op, Aura, Die, Text string
	Rank, Amount, Turns                     int
}

// MaxHits keeps one attack to something that a player can follow.
const MaxHits = 10

// All gives the parts in order, also for a move that is just one.
func (m Move) All() []Part {
	if len(m.Parts) > 0 {
		return m.Parts
	}
	return []Part{{deed: m.deed}}
}

// Attacks says if any part is an attack.
func (m Move) Attacks() bool { return m.Strikes() > 0 }

// Strikes counts the hits of every part together.
func (m Move) Strikes() (n int) {
	for _, x := range m.All() {
		n += x.deed.Strikes()
	}
	return n
}

// Calls lists the enemies that it summons.
func (m Move) Calls() (who []string) {
	for _, x := range m.All() {
		if x.Summon != "" {
			who = append(who, x.Summon)
		}
	}
	return who
}

// Strikes is how many hits it has, and none if it isn't an attack.
func (d deed) Strikes() int { return strikes(d.Damage > 0, d.Hits) }

func strikes(attacks bool, hits int) int {
	if !attacks {
		return 0
	}
	return cmp.Or(hits, 1)
}

// IsEffect says if a part is anything but an attack, a guard or a summon.
func (x Part) IsEffect() bool { return x.deed == deed{} }

// Does is the effect of a part that is one.
func (x Part) Does() Effect {
	return Effect{When: "move", Effect: x.Effect, To: x.To, Rank: x.Rank, Script: x.Script, Op: x.Op, Aura: x.Aura, Die: x.Die, Text: x.Text, Amount: x.Amount, Turns: x.Turns}
}

func (p *Pack) move(v *checks, id string, m Move) {
	v.want(m.Name != "" && m.Turns > 0 && m.Threshold >= 0, id, "need a name, turns, and a threshold that isn’t negative")
	v.want(!m.Releases || m.Threshold > 0 || m.Preventable, id, "nothing can break this move, so it never releases a guard")
	v.want(m.deed == deed{} || len(m.Parts) == 0, id, "put the attack, guard or summon in parts too, so that they have an order")
	if len(m.Parts) == 0 {
		p.deed(v, id, m.deed)
		return
	}
	guards := 0
	for i, x := range m.Parts {
		guards += min(1, x.Guard)
		p.part(v, fmt.Sprintf("%s part %d", id, i+1), x)
	}
	v.want(guards < 2, id, "an enemy only holds one guard, so a move can’t have two")
	v.want(slices.ContainsFunc(m.Parts, func(x Part) bool { return !x.IsEffect() || !p.Silent(x.Does()) }), id, "need a part that players can read")
}

func (p *Pack) part(v *checks, at string, x Part) {
	if !x.IsEffect() {
		v.want(x == Part{deed: x.deed}, at, "choose one thing for each part: an attack, a guard, a summon or an effect (only an effect uses to, text or turns)")
		p.deed(v, at, x.deed)
		return
	}
	p.validateEffect(v, at, holder{kind: "move"}, x.Does())
	p.Meaning(x.Does()).checkPart(v, at)
}

// CheckPart finds what a move can't do. Only an attack shows players a number
// that counts everything, and nothing stops a move that has begun.
func (e Effect) checkPart(v *checks, at string) {
	a, to := ActionOf(e.Op), e.Reaches()
	v.want(e.Op != "damage" || to != "target" && to != "player" && to != "all", at, "write damage = "+fmt.Sprint(max(1, e.Amount))+" for an attack on the player")
	v.want(e.Op != "interrupt" || to != "self", at, "nothing can interrupt a move once it has begun")
	v.want(a.Kind != "after" || a.Bare || a.Counted || e.Amount > 0, at, e.Op+" needs an amount")
}

func (p *Pack) deed(v *checks, at string, d deed) {
	does := 0
	for _, one := range []bool{d.Damage > 0, d.Guard > 0, d.Summon != ""} {
		if one {
			does++
		}
	}
	v.want(does == 1, at, "choose an attack, a guard, a summon or parts")
	v.want(min(d.Damage, d.Guard) >= 0, at, "negative move amount")
	v.want(d.Hits == 0 || d.Damage > 0 && d.Hits > 1 && d.Hits <= MaxHits, at, fmt.Sprintf("hits needs damage, and a number from 2 to %d", MaxHits))
	if d.Summon != "" {
		refs(v, at, p.Enemies, d.Summon)
	}
	d.guards(v, at)
}

func (d deed) guards(v *checks, at string) {
	if d.Guard == 0 {
		v.want(d.Protection == 0 && d.Duration == 0 && !d.Removable, at, "only a guard uses protection, duration and removable")
		return
	}
	v.want(d.Guard <= MaxFoes && d.Protection > 0 && d.Protection < 100 && d.Duration > 0, at, "invalid guard target, protection or duration")
}
