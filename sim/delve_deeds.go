package sim

import (
	"fmt"
)

// A rowDeed is one thing that can happen in the row, such as hurt(4). Like the deeds in a
// fight, a card has lists of them, for when you reach it or get past it. Its text is
// written from the same lists. content_delve_deeds.go reads them.
//
// Some have the same name as a deed in a fight. They mean the same to the player, but the
// row never sees a fight, so what they do is written here.
//
// To add one, put it in the list called rowDeeds.

type rowDeed struct {
	name string
	n    Levels // how much, for each level. Nothing happens if it's none

	// What it does. Each kind of list looks for the ones that mean something there.
	do       func(v *delver, n int, m passing) // to you, when it happens
	aura     AuraID                            // which one it gives someone
	yours    bool                              // that's you, and not the monsters
	leader   bool                              // only one of the monsters gets it
	power    power                             // what a tool lets you do to the card it's on
	disturbs bool                              // it makes monsters a level higher, but only once
	appraise func(a *appraisal, n int)         // to what treasure is worth

	// How a card says it, or nil if it can't be in that kind of list.
	say    func(n int) string             // when it happens to you
	found  func(n int) string             // at a stop on the map
	costly bool                           // it's what you'd pay to open that stop
	near   func(who string, n int) string // to whatever's beside it
	each   func(who string, n int) string // for everything beside it
	starts func(n int) string             // when a fight starts
	on     func(n int) string             // while a tool is on a card
	can    func(n int) string             // at a level that monsters have reached
}

// power is something a tool does for as long as it's on a card.
type power string

const (
	skipping power = "skip"  // an obstacle's challenge
	hushing  power = "hush"  // no threat, and nothing beside it wakes up
	raising  power = "level" // makes it that many levels higher
)

// nearby is what goes on between a card and the ones beside it that match something: a
// kind, a tag, or an ID.
type nearby struct {
	who  string
	does []rowDeed
}

// passing is what a deed gets to know about what you're walking past.
type passing struct {
	from  string // its name
	quiet bool   // it's been opened without a sound
	out   bool   // it's a fire, and there's water beside it
}

// rowDeeds is all of them, by what they're called in Lua.
var rowDeeds = map[string]func(*given) rowDeed{
	"hurt": func(g *given) rowDeed {
		return rowDeed{n: g.levels("health"), say: counting("lose %d health"), do: func(v *delver, n int, m passing) {
			if !m.out {
				v.wound(n)
			}
		}}
	},
	"threat": func(g *given) rowDeed {
		say := counting("+%d threat")
		return rowDeed{n: g.levels("threat"), say: say, found: say, costly: true, do: func(v *delver, n int, m passing) {
			if !m.quiet {
				v.addThreat(n)
			}
		}}
	},
	"gain": func(g *given) rowDeed {
		id := AuraID(g.id("an aura"))
		return rowDeed{
			n: g.stacks(), aura: id, yours: true, say: id.startsWith,
			do:     func(v *delver, n int, m passing) { v.comeBy(id, n, m.from) },
			starts: func(n int) string { return "you start the fight " + id.stacked(n) },
		}
	},
	"lower_threat": yourDeed("threat", "dealing with it is -%d threat", func(v *delver, n int) { v.addThreat(-n) }),
	"strain":       yourDeed("Strain", "+%d Strain", (*delver).strain),
	"clear_strain": yourDeed("Strain", "clear %d Strain", (*delver).ease),
	"heal": func(g *given) rowDeed {
		r := yourDeed("health", "heal %d", (*delver).recover)(g)
		r.each = func(who string, n int) string { return fmt.Sprintf("%d more for each %s beside it", n, who) }
		return r
	},
	"favour":   yourDeed("a percentage", "%d%% more boons and fewer banes, for the rest of the level", (*delver).pray),
	"keepsake": yourDeed("a percentage", "%d%% chance of a keepsake, if there's a tree left to open", (*delver).findKeepsake),
	"gold": func(g *given) rowDeed {
		r := findDeed("gold", "%d gold", (*delver).findGold)(g)
		r.appraise = func(a *appraisal, n int) { a.extra += n }
		r.each = func(who string, n int) string { return fmt.Sprintf("+%d gold for each %s beside it", n, who) }
		return r
	},
	"items": findDeed("items", "%d items", (*delver).findItems),

	// To monsters, or whatever's beside a card.
	"apply": func(g *given) rowDeed {
		id := AuraID(g.id("an aura"))
		return rowDeed{
			n: g.stacks(), aura: id,
			near: func(who string, n int) string { return fmt.Sprintf("%s beside it start %s", who, id.stacked(n)) },
			each: func(who string, n int) string { return fmt.Sprintf("%s for each %s beside it", id.stacked(n), who) },

			starts: func(n int) string { return "monsters start " + id.stacked(n) },
			can:    func(n int) string { return fmt.Sprintf("each is %s: %s", id.stacked(n), id.Kind().Text) },
		}
	},
	"apply_one": func(g *given) rowDeed {
		id := AuraID(g.id("an aura"))
		return rowDeed{n: g.stacks(), aura: id, leader: true, can: func(n int) string { return fmt.Sprintf("one is %s: %s", id.stacked(n), id.Kind().Text) }}
	},
	"disturb": func(*given) rowDeed {
		return rowDeed{n: Levels{1, 1, 1}, disturbs: true, near: func(who string, _ int) string { return who + " beside it are a level higher" }}
	},
	"level": func(g *given) rowDeed {
		return rowDeed{
			n: g.levels("levels"), power: raising,
			appraise: func(a *appraisal, n int) { a.level += n }, near: beingBeside("%s beside it is %d level higher"),
			on: func(n int) string {
				if n == 1 {
					return "makes a card a level higher"
				}
				return fmt.Sprintf("makes a card %d levels higher", n)
			},
		}
	},
	"worth": func(g *given) rowDeed {
		return rowDeed{n: g.levels("a percentage"), appraise: func(a *appraisal, n int) { a.more += n }, near: beingBeside("%s beside it is worth %d%% more")}
	},
	"worth_less": func(g *given) rowDeed {
		return rowDeed{n: g.levels("a percentage"), appraise: func(a *appraisal, n int) { a.less = min(100, max(a.less, n)) }, near: beingBeside("%s beside it is worth %d%% less")}
	},

	// While a tool is on a card.
	"skip": powerDeed(skipping, "skip an obstacle"),
	"hush": powerDeed(hushing, "open it without a sound"),
}

func powerDeed(p power, text string) func(*given) rowDeed {
	return func(*given) rowDeed {
		return rowDeed{n: Levels{1, 1, 1}, power: p, on: func(int) string { return text }}
	}
}

// appraisal is what a treasure is worth, while it's being worked out.
type appraisal struct {
	level int
	extra int // gold
	more  int // in percent
	less  int // the worst of them, in percent
}

func beingBeside(format string) func(string, int) string {
	return func(who string, n int) string { return fmt.Sprintf(format, who, n) }
}

// yourDeed is one that's only a number, and something that happens to you.
func yourDeed(what, say string, do func(*delver, int)) func(*given) rowDeed {
	return func(g *given) rowDeed {
		return rowDeed{n: g.levels(what), say: counting(say), do: func(v *delver, n int, _ passing) { do(v, n) }}
	}
}

func findDeed(what, say string, do func(*delver, int)) func(*given) rowDeed {
	return func(g *given) rowDeed {
		r := yourDeed(what, say, do)(g)
		r.found = r.say
		return r
	}
}

func counting(format string) func(int) string {
	return func(n int) string { return fmt.Sprintf(format, n) }
}

// happen does everything in a list, unless something in it ends the run.
func (v *delver) happen(all []rowDeed, level int, m passing) {
	for _, r := range all {
		if n := r.n.At(level); n > 0 && v.outcome == Ongoing {
			r.do(v, n, m)
		}
	}
}

// times is a list with several times as much of everything.
func times(all []rowDeed, n int) []rowDeed {
	var more []rowDeed
	for _, r := range all {
		for level := range r.n {
			r.n[level] *= n
		}
		more = append(more, r)
	}
	return more
}

// comeBy gives you an aura. One that can't outlast a fight waits for the next one this
// round.
func (v *delver) comeBy(id AuraID, n int, from string) {
	if id.Kind().Outlasts() {
		v.last(id, n, from)
		return
	}
	for range n {
		v.Delve.Pending = append(v.Delve.Pending, id)
	}
	v.emit(Event{Kind: AuraGained, Text: id.Kind().Name})
}

func (v *delver) pray(n int) {
	v.Delve.Favour += n
	v.emit(Event{Kind: FavourGained, Amount: n})
}

// startsWith is how a card says that you get an aura.
func (id AuraID) startsWith(n int) string {
	if id.Kind().Outlasts() {
		return fmt.Sprintf("you're %s: %s", id.stacked(n), id.Kind().Text)
	}
	return fmt.Sprintf("you start your next fight this round %s", id.stacked(n))
}
