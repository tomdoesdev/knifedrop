package sim

import (
	"fmt"
	"strings"
)

// use is what a card, item, or ability does. The fields are in the order they
// happen.
type use struct {
	damage  int
	sweeps  bool // the damage is to the ranks either side, too
	push    bool
	delay   bool
	block   int
	heal    int
	recover int
	draw    int
	aura    Aura // for whoever it hits, or for you if it isn't aimed
	stacks  int  // of the aura, or 0 if it doesn't give one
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
	say(c.Pay > 0, "lose %d health", c.Pay)
	say(u.damage > 0, "%d damage%s", u.damage, where)
	say(c.Reach, "ignores enemies in the way")
	say(u.push, "push back %d ranks", pushRanks)
	say(u.delay, "delays it a turn, but then it hits harder")
	say(u.block > 0, "%d block", u.block)
	say(u.heal > 0, "heal %d", u.heal)
	say(u.recover > 0, "lower your exertion by %d", u.recover)
	say(u.draw == 1, "draw a card")
	say(u.draw > 1, "draw %d cards", u.draw)
	if u.stacks > 0 {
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
		f.damage(target, u.damage)
	}
	if u.delay {
		f.delay(target) // after the damage, which might have broken it
	}
	if u.push {
		f.push(target)
	}
}

// receivers is everyone who would get its aura.
func (u use) receivers(f *Fight, target Rank) []Subject {
	if u.stacks == 0 {
		return nil
	}
	if !u.targeted {
		return []Subject{You}
	}
	var who []Subject
	for _, e := range f.Enemies {
		if e.At == target || u.sweeps && target.swept(e.At) {
			who = append(who, e.num)
		}
	}
	return who
}
