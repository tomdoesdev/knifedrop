package sim

import (
	"errors"
	"math/rand/v2"
	"slices"
)

const (
	offerEvery     = 2 // fights you win
	offerSize      = 3
	MostTechniques = 2 // on one piece of gear
)

var (
	ErrNoOffer    = errors.New("there's nothing to learn right now")
	ErrNotOffered = errors.New("you aren't being offered that")
	ErrWrongGear  = errors.New("that isn't for anything you're using")
	ErrKnown      = errors.New("that gear already has it")
	ErrNotOnGear  = errors.New("that card isn't on the gear it's for")
	ErrKeepsBad   = errors.New("you can't train your way out of bad gear")
	ErrSignature  = errors.New("without that card, it wouldn't be the same gear")
	ErrGearFull   = errors.New("that gear already has two techniques, so it has to replace one of those")
)

// offerTechniques gives you something to choose from after some of your wins.
// What you're offered depends on the run's seed, and never on the fight.
func (r *Run) offerTechniques() {
	r.won++
	if r.won%offerEvery != 0 {
		return
	}
	all := r.newTechniques()
	if len(all) == 0 {
		return
	}
	luck := rand.New(rand.NewPCG(r.seed, 1<<32+uint64(r.won))) // so it can't change the fights
	luck.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	r.Offer = all[:min(offerSize, len(all))]
	r.emit(Event{Kind: TechniquesOffered, Amount: len(r.Offer)})
}

// newTechniques is everything you could learn that your gear doesn't have yet.
func (r *Run) newTechniques() []CardID {
	var all []CardID
	for _, g := range r.Worn {
		for _, id := range r.techniquesFor(g) {
			if indexOf(g.Cards, id) < 0 {
				all = append(all, id)
			}
		}
	}
	return all
}

// techniquesFor is everything your class could learn to do with some gear.
func (r *Run) techniquesFor(g Gear) []CardID {
	kind, _ := FindGear(g.ID)
	return r.Adventurer.Kind().Class.Kind().Techniques(kind.Type)
}

// GearFor is what you're wearing that a technique would go on, or nil.
func (r *Run) GearFor(technique CardID) *Gear {
	i := slices.IndexFunc(r.Worn, func(g Gear) bool { return slices.Contains(r.techniquesFor(g), technique) })
	if i < 0 {
		return nil
	}
	return &r.Worn[i]
}

func (r *Run) canLearn(c Command) error {
	if len(r.Offer) == 0 {
		return ErrNoOffer
	}
	if !slices.Contains(r.Offer, c.Item) {
		return ErrNotOffered
	}
	g := r.GearFor(c.Item)
	if g == nil {
		return ErrWrongGear
	}
	if indexOf(g.Cards, c.Item) >= 0 {
		return ErrKnown
	}
	return g.canReplace(c.Replace)
}

func (g Gear) canReplace(id CardID) error {
	kind, _ := FindGear(g.ID)
	switch {
	case indexOf(g.Cards, id) < 0:
		return ErrNotOnGear
	case id.Kind().Negative():
		return ErrKeepsBad
	case id == kind.Signature && countOf(id, g.Cards) == 1:
		return ErrSignature
	case g.Techniques() >= MostTechniques && !id.Kind().Technique:
		return ErrGearFull
	}
	return nil
}

// Techniques is how many it has.
func (g Gear) Techniques() int {
	n := 0
	for _, card := range g.Cards {
		if card.Kind().Technique {
			n++
		}
	}
	return n
}

func (r *Run) learn(c Command) {
	g := r.GearFor(c.Item)
	learned := r.newCard(c.Item)
	g.Cards[indexOf(g.Cards, c.Replace)] = learned
	r.Offer = nil
	e := cardEvent(TechniqueLearned, learned)
	e.Text = c.Replace.Kind().Name
	r.emit(e)
}
