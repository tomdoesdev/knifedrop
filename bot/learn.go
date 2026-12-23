package bot

import (
	"slices"
	"sync"

	"knifedrop/headless"
	"knifedrop/sim"
)

// learn picks the best technique on offer, in place of the worst card it can
// replace. It refuses them all if none would be better than what it has.
func (b *Bot) learn(r *sim.Run) sim.Command {
	if b.Style.NoTechniques {
		return sim.Command{Kind: sim.Refuse}
	}
	options := slices.DeleteFunc(r.Legal(), func(c sim.Command) bool { return c.Kind != sim.Learn })
	if len(options) == 0 {
		return sim.Command{Kind: sim.Refuse}
	}
	if b.Style.AnyTechnique {
		return options[b.rng.IntN(len(options))]
	}
	best, gain := sim.Command{Kind: sim.Refuse}, 0.0
	for _, c := range options {
		if g := worth(r.Adventurer, c.Item) - worth(r.Adventurer, c.Replace); g > gain {
			best, gain = c, g
		}
	}
	return best
}

type user struct {
	who  sim.AdventurerID
	card sim.CardID
}

var worths sync.Map // from user to a function that works it out once

// worth is how well someone does with two of a card in their deck, on average,
// over some made-up fights. The shuffles are the same for every card, so only
// the card makes a difference.
func worth(who sim.AdventurerID, card sim.CardID) float64 {
	f, _ := worths.LoadOrStore(user{who, card}, sync.OnceValue(func() float64 { return practise(who, card) }))
	return f.(func() float64)()
}

const practiceShuffles = 12 // of each made-up fight

func practise(who sim.AdventurerID, card sim.CardID) float64 {
	fights := [][]headless.EnemySetup{
		{{ID: "ogre", At: sim.Square{}}},
		{{ID: "skeleton", At: sim.Square{}}, {ID: "skeleton", At: sim.Square{Col: 1}}, {ID: "archer", At: sim.Square{Row: 1}}},
		{{ID: "cutthroat", At: sim.Square{}}, {ID: "ghoul", At: sim.Square{Col: 1}}, {ID: "drummer", At: sim.Square{Row: 1}}},
	}
	b, total := New(Style{NoRummage: true}, 1), 0.0
	for seed := range uint64(practiceShuffles) {
		for _, enemies := range fights {
			f, err := headless.StartFight(headless.Setup{Seed: seed, Enemies: enemies, Bringing: headless.Bringing{
				Adventurer: who, Health: sim.StartingHealth * 4 / 5, // so healing counts
				Deck: append(slices.Clone(practiceDeck), card, card),
			}})
			if err != nil {
				panic(err)
			}
			for f.Outcome == sim.Ongoing {
				for _, s := range b.planTurn(f, false) {
					if f.Outcome != sim.Ongoing || f.Check(s.cmd) != nil {
						break // a card it drew changed things
					}
					if _, err := f.Apply(s.cmd); err != nil {
						panic(err)
					}
				}
			}
			total += max(-float64(sim.StartingHealth), b.score(f, false)) // dying is bad, but not a thousand times as bad
		}
	}
	return total / float64(practiceShuffles*len(fights))
}

var practiceDeck = []sim.CardID{"slash", "slash", "cleave", "block", "block", "bash", "brace", "hunker", "focus", "lunge"}
