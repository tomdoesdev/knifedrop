package sim

import (
	"fmt"
	"slices"
)

// A rowDeed is one thing that can happen on the board, such as hurt(4). Like the deeds in a
// fight, a card has lists of them, for when you reach it or get past it. Its text is
// written from the same lists. content_delve_deeds.go reads them.
//
// Some have the same name as a deed in a fight. They mean the same to the player, but the
// board never sees a fight, so what they do is written here.
//
// To add one, put it in the list called rowDeeds.

type rowDeed struct {
	name string
	n    Levels // how much, for each level. Nothing happens if it's none
	term Term   // for how long, if it gives someone an aura

	// What it does. Each kind of list looks for the ones that mean something there.
	do     func(v *delver, n int, m passing) // to you, or to the card itself, when it happens
	aura   AuraID                            // which one it gives someone
	yours  bool                              // that's you, and not the monsters
	leader bool                              // only one of the monsters gets it
	enemy  EnemyID                           // who it lets loose
	raises bool                              // it makes the card it's on that many levels higher

	show func(n int) Signs // how it says it in signs

	// How a card says it, or nil if it can't be in that kind of list.
	say    func(n int) string             // when it happens to you
	itself func(n int) string             // when it happens to the card
	found  func(n int) string             // at a stop on the map
	here   string                         // what else a stop is for
	costly bool                           // it's what you'd pay to open that stop
	near   func(who string, n int) string // to whatever's beside it
	each   func(who string, n int) string // for everything beside it
	starts func(n int) string             // when a fight starts
	upon   func(n int) string             // while a tool is on a card
	can    func(n int) string             // at a level that monsters have reached
}

// nearby is what goes on between a card and the ones beside it that match something: a
// kind, a tag, or an ID.
type nearby struct {
	who  string
	does []rowDeed
}

// passing is what a deed gets to know about what you're walking past.
type passing struct {
	from string     // its name
	card *DelveCard // nil for a stop on the map
}

// The rules look for these two, to know what a stop on the map is for, and this one to know
// when a card grows.
const (
	campHere = "make_camp"
	goesDown = "go_down"
	growing  = "grow"
)

// rowDeeds is all of them, by what they're called in Lua.
var rowDeeds = map[string]func(*given) rowDeed{
	// To you.
	"hurt": yourDeed("health", "lose %d health", SignHurting, (*delver).wound),
	"threat": func(g *given) rowDeed {
		r := findDeed("threat", "+%d threat", SignThreat, (*delver).addThreat)(g)
		r.costly = true
		return r
	},
	"gain": func(g *given) rowDeed {
		r := g.rowGift()
		r.yours = true
		r.say = func(n int) string { return "you get " + r.meaning(n, youHave) }
		r.do = func(v *delver, n int, m passing) { v.last(r.aura, n, r.term.or(r.aura.Kind().usual).Until, m.from) }
		r.starts = func(n int) string { return "you start the fight with " + r.named(n) }
		r.show = r.coin(youHave)
		return r
	},
	"strain": yourDeed("Strain", "+%d Strain", SignBadCard, (*delver).strain),
	"clear_strain": func(g *given) rowDeed {
		r := yourDeed("Strain", "clear %d Strain", SignBadCard, (*delver).ease)(g)
		r.show = func(n int) Signs {
			return slices.Concat(Signs{{Means: SignBadCard, N: n}}, means(SignThen, SignClearing))
		}
		return r
	},
	"heal":         yourDeed("health", "heal %d", SignHealing, (*delver).recover),
	"catch_breath": simpleDeed("you catch your breath, so it counts as a gap", SignResting, (*delver).catchBreath),
	"experience":   yourDeed("experience", "+%d experience", SignLearning, (*delver).learn),
	"offer_memory": yourDeed("cards to choose from", "choose 1 of %d cards for your own deck", SignFinding, func(v *delver, n int) { v.findMemories(n, 1) }),
	"follow": func(g *given) rowDeed {
		id := EnemyID(g.id("an enemy"))
		return rowDeed{n: once, enemy: id, show: unnumbered(SignSummoning), say: func(int) string { return article(id.Name()) + " joins your next fight" },
			do: func(v *delver, _ int, _ passing) { v.follow(id) }}
	},
	"items": findDeed("items", "%d items", SignItems, (*delver).findItems),

	// To the card itself.
	growing: func(*given) rowDeed {
		return rowDeed{n: once, do: func(v *delver, _ int, m passing) { v.grow(m.card) }, itself: func(int) string { return "grows" }, show: unnumbered(SignGrowing)}
	},

	// At a stop on the map. They're only there for the rules to find, because what they do is
	// up to the map.
	campHere: func(g *given) rowDeed {
		r := mapDeed("rest to clear Strain. The first time, you get a Well Rested card too", SignCamping)(g)
		r.show = func(int) Signs {
			return Signs{{Means: SignBadCard, N: 1}, {Means: SignThen}, {Means: SignClearing}, {Means: SignThreat, N: RestThreat, Plus: true}}
		}
		return r
	},
	goesDown: mapDeed("the way down", SignGoingDown),

	// To monsters, or whatever's beside a card.
	"apply": func(g *given) rowDeed {
		r := g.rowGift()
		r.near = func(who string, n int) string { return fmt.Sprintf("%s beside it start with %s", who, r.named(n)) }
		r.each = func(who string, n int) string { return fmt.Sprintf("%s for each %s beside it", r.named(n), who) }
		r.starts = func(n int) string { return "monsters start with " + r.named(n) }
		r.can = func(n int) string { return "each has " + r.meaning(n, theyHave) }
		r.show = r.coin(theyHave)
		return r
	},
	"apply_one": func(g *given) rowDeed {
		r := g.rowGift()
		r.leader = true
		r.can = func(n int) string { return "one has " + r.meaning(n, theyHave) }
		r.show = r.coin(theyHave)
		return r
	},
	"level": func(g *given) rowDeed {
		return rowDeed{n: g.levels("levels"), raises: true, show: numberedAs(SignGrowing), upon: func(n int) string {
			if n == 1 {
				return "makes a card a level higher"
			}
			return fmt.Sprintf("makes a card %d levels higher", n)
		}}
	},
}

var once = Levels{1, 1, 1}

// yourDeed is one that's only a number, and something that happens to you.
func yourDeed(what, say, sign string, do func(*delver, int)) func(*given) rowDeed {
	return func(g *given) rowDeed {
		return rowDeed{n: g.levels(what), say: counting(say), show: numberedAs(sign), do: func(v *delver, n int, _ passing) { do(v, n) }}
	}
}

// simpleDeed is one that doesn't even have a number.
func simpleDeed(text, sign string, do func(*delver)) func(*given) rowDeed {
	return func(*given) rowDeed {
		return rowDeed{n: once, say: func(int) string { return text }, show: unnumbered(sign), do: func(v *delver, _ int, _ passing) { do(v) }}
	}
}

func findDeed(what, say, sign string, do func(*delver, int)) func(*given) rowDeed {
	return func(g *given) rowDeed {
		r := yourDeed(what, say, sign, do)(g)
		r.found = r.say
		return r
	}
}

func mapDeed(text, sign string) func(*given) rowDeed {
	return func(*given) rowDeed {
		return rowDeed{n: once, here: text, show: unnumbered(sign), do: func(*delver, int, passing) {}}
	}
}

func counting(format string) func(int) string {
	return func(n int) string { return fmt.Sprintf(format, n) }
}

func numberedAs(sign string) func(int) Signs {
	return func(n int) Signs { return Signs{{Means: sign, N: n}} }
}

func unnumbered(sign string) func(int) Signs {
	return func(int) Signs { return means(sign) }
}

// gives is the aura it gives someone, and where that came from.
func (r rowDeed) gives(n int, from string) AuraStack {
	return AuraStack{Aura: r.aura, Stacks: n, From: from, Term: r.term}
}

func (r rowDeed) coin(on holder) func(int) Signs {
	return func(n int) Signs {
		coin := r.aura.Kind().Sign(n, r.term)
		coin.On = on
		return Signs{coin}
	}
}

// on is whose aura it is.
func (r rowDeed) on() holder {
	if r.yours {
		return youHave
	}
	return theyHave
}

// happen does everything in a list, unless something in it ends the run.
func (v *delver) happen(all []rowDeed, level int, m passing) {
	for _, r := range all {
		if n := r.n.At(level); n > 0 && v.outcome == Ongoing {
			r.do(v, n, m)
		}
	}
}

// named is the aura it gives someone, and how long for.
func (r rowDeed) named(n int) string { return r.aura.Kind().named(n, r.term) }

// meaning is the same, and what that does.
func (r rowDeed) meaning(n int, on holder) string {
	a := r.aura.Kind()
	return fmt.Sprintf("%s: %s", r.named(n), a.explained(n, on, Term{Until: r.term.or(a.usual).Until}))
}
