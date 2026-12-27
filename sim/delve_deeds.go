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

	show func(n int) Signs // how it says it in signs

	// How a card says it, or nil if it can't be in that kind of list.
	say    func(n int) string // when it happens to you
	itself func(n int) string // when it happens to the card
	found  func(n int) string // at a stop on the map
	here   string             // what else a stop is for
	costly bool               // it's what you'd pay to go there, or open it
	needs  string             // what you have to choose for it, if it's an offer: a card, or a fragment

	allowed func(d *Delve, p *Person, c Command) error // whether an offer could do it, if it can't always
	near    func(who string, n int) string             // to whatever's beside it
	each    func(who string, n int) string             // for everything beside it
	starts  func(n int) string                         // when a fight starts
	can     func(n int) string                         // at a level that monsters have reached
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

	chose Command // for an offer
}

// The rules look for these, to know which stop goes down, which offer gives a card a star, and when
// a card on the board grows.
const (
	goesDown = "go_down"
	starring = "add_star"
	growing  = "grow"
)

// rowDeeds is all of them, by what they're called in Lua.
var rowDeeds = map[string]func(*given) rowDeed{
	// To you.
	"hurt": yourDeed("health", "lose %d health", SignHurting, (*delver).wound),
	"threat": func(g *given) rowDeed {
		r := findDeed("threat", "gain %d threat", SignThreat, (*delver).addThreat)(g)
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
	"strain": yourDeed("Strain", "add %d Strain to your deck", SignBadCard, (*delver).strain),
	"clear_strain": func(g *given) rowDeed {
		r := yourDeed("Strain", "clear %d Strain", SignBadCard, (*delver).ease)(g)
		r.show = func(n int) Signs {
			return slices.Concat(Signs{{Means: SignBadCard, N: n}}, means(SignThen, SignClearing))
		}
		return r
	},
	"heal":         yourDeed("health", "heal %d health", SignHealing, (*delver).recover),
	"catch_breath": simpleDeed("you start the next fight rested", SignResting, (*delver).catchBreath),
	"memories":     yourDeed("memories", "gain %d memories", SignLearning, (*delver).recallSome),
	"offer_memory": yourDeed("cards to choose from", "choose 1 of %d cards to add to your deck", SignFinding, func(v *delver, n int) { v.findMemories(n, 1) }),
	"follow": func(g *given) rowDeed {
		id := EnemyID(g.id("an enemy"))
		return rowDeed{n: once, enemy: id, show: unnumbered(SignSummoning), say: func(int) string { return article(id.Name()) + " joins your next fight" },
			do: func(v *delver, _ int, _ passing) { v.follow(id) }}
	},
	"items": func(g *given) rowDeed {
		r := findDeed("items", "%d items", SignItems, (*delver).findItems)(g)
		r.found = plural("item")
		r.say = func(n int) string { return "find " + r.found(n) }
		return r
	},

	// To the card itself.
	growing: func(*given) rowDeed {
		return rowDeed{n: once, do: func(v *delver, _ int, m passing) { v.grow(m.card) }, itself: func(int) string { return "grows" }, show: unnumbered(SignGrowing)}
	},

	// These are mostly for what a stop on the map offers you.
	"rest":      simpleDeed("sleep, which ends anything that lasts until you rest", SignResting, (*delver).sleep),
	"heal_part": yourDeed("a percentage", "heal %d%% of your maximum health", SignHealing, (*delver).healPart),
	"heal_lost": yourDeed("a percentage", "heal %d%% of the health you've lost on this stair", SignHealing, (*delver).healLost),
	"equipment_slot": func(g *given) rowDeed {
		r := findDeed("equipment slots", "%d more equipment slot", SignSlot, (*delver).gainSlots)(g)
		r.say, r.allowed = counting("gain %d equipment slot"), canHoldMore
		return r
	},
	"imbue_slot": func(g *given) rowDeed {
		r := findDeed("imbue slots", "%d more imbue slot", SignImbuing, (*delver).gainImbueSlots)(g)
		r.say = counting("gain %d imbue slot, so you can use another memory fragment")
		return r
	},
	"offer_fragments": findDeed("fragments to choose from", "1 of %d memory fragments", SignFragment, (*delver).findFragments),
	starring:          choosingDeed("add a star to 1 of your cards", SignStar, needsCard, canStar, (*delver).addStar),
	"forget_card":     choosingDeed("forget 1 of your cards, which takes it out of your deck", SignForgetting, needsCard, canForget, (*delver).forgetCard),
	"copy_fragment":   choosingDeed("copy a memory fragment that you already have", SignFragment, needsFragment, canCopy, (*delver).copyFragment),

	// This is only there for the rules to find, because what it does is up to the map.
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

// choosingDeed is for an offer that asks you what it's for.
func choosingDeed(text, sign, needs string, allowed func(*Delve, *Person, Command) error, do func(*delver, passing)) func(*given) rowDeed {
	return func(*given) rowDeed {
		return rowDeed{n: once, needs: needs, allowed: allowed, say: func(int) string { return text }, show: unnumbered(sign), do: func(v *delver, _ int, m passing) { do(v, m) }}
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

// plural is how many there are of something, such as 1 item or 2 items.
func plural(one string) func(int) string {
	return func(n int) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %ss", n, one)
	}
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
