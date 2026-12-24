package sim

import (
	"fmt"
	"strings"
)

// use is what a card, item, or ability does. The fields are in the order they
// happen.
type use struct {
	damage  int
	hits    int  // how many times, if it's more than once
	sweeps  bool // the damage is to the ranks either side, too
	push    bool
	drag    bool
	delay   bool
	slip    bool // someone's attack
	aside   bool // push back everyone else who can reach you
	block   int
	heal    int
	recover int
	draw    int
	aura    Aura // for whoever it hits, or for you if it isn't aimed
	stacks  int  // of the aura, or 0 if it doesn't give one
	all     bool // the aura is for every enemy in the line
	script  script

	targeted bool
}

// describe says what it does. Scripts have to describe themselves.
func (u use) describe(c CardKind) string {
	var text []string
	say := func(applies bool, format string, args ...any) {
		if applies {
			text = append(text, fmt.Sprintf(format, args...))
		}
	}
	where := ""
	if u.sweeps {
		where = " to it and the ranks either side"
	} else if c.Item() {
		where = " to any enemy"
	}
	say(u.damage > 0, "%d damage%s", u.damage, where)
	say(u.hits > 0, "%d times", u.hits)
	say(u.slip, "someone you've hit this turn misses you with a quick attack, and you hook them")
	say(u.aside, "push back anyone else in the front")
	say(c.Reach, "ignores enemies in the way")
	say(u.push, "push back %d ranks", pushRanks)
	say(u.drag, "drag it to the front")
	say(u.delay, "delays it a turn, but then it hits harder")
	say(u.block > 0, "%d block", u.block)
	say(u.heal > 0, "heal %d", u.heal)
	say(u.recover > 0, "lower your exertion by %d", u.recover)
	say(u.draw == 1, "draw a card")
	say(u.draw > 1, "draw %d cards", u.draw)
	if u.all {
		text = append(text, "every enemy is "+u.aura.named(u.stacks))
	} else if u.stacks > 0 {
		text = append(text, u.aura.named(u.stacks))
	}
	say(c.Charges > 0, "%d uses", c.Charges)
	return strings.Join(text, ", ")
}

// happen does everything, in order.
func (u use) happen(f *Fight, target Rank) {
	getsAura := u.receivers(f, target) // found first, because pushing moves them
	u.strike(f, target)
	if u.block > 0 {
		f.gainBlock(u.block)
	}
	f.heal(u.heal)
	if u.recover > 0 {
		f.calm(u.recover)
	}
	f.draw(u.draw)
	for _, who := range getsAura {
		f.giveAura(who, u.aura.ID, u.stacks)
	}
	if u.script != nil {
		u.script(f, target)
	}
}

// strike does everything to whoever it's aimed at, except give them an aura.
func (u use) strike(f *Fight, target Rank) {
	if u.sweeps {
		f.sweep(target, u.damage)
	} else if u.damage > 0 {
		f.rain(target, u.damage, max(1, u.hits))
	}
	if u.slip {
		f.dodge(target)
	}
	if u.aside {
		f.sidestep(target)
	}
	if u.delay {
		f.delay(target) // after the damage, which might have broken it
	}
	if u.push {
		f.push(target)
	}
	if u.drag {
		f.drag(target)
	}
}

// receivers is everyone who would get its aura.
func (u use) receivers(f *Fight, target Rank) []Subject {
	if u.stacks == 0 {
		return nil
	}
	if u.all {
		return f.inLine()
	}
	if !u.targeted {
		return []Subject{You}
	}
	return u.aimedAt(f, target)
}

// aimedAt is everyone it hits when you aim it at a rank.
func (u use) aimedAt(f *Fight, target Rank) []Subject {
	var who []Subject
	for _, e := range f.Enemies {
		if e.At == target || u.sweeps && target.swept(e.At) {
			who = append(who, e.num)
		}
	}
	return who
}

// rain is one blow, or several in the same place. Only the first gets any bonus that an
// attack uses up.
func (f *Fight) rain(target Rank, n, times int) {
	bonus, later := f.bonus, min(f.bonus, f.lastingBonus())
	for i := range times {
		if i > 0 {
			f.bonus = later
		}
		f.hit(target, n)
	}
	f.bonus = bonus
}
