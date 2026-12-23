package main

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/headless"
	"knifedrop/sim"
)

// view is everything the page needs to draw the fight.
type view struct {
	Seed      uint64      `json:"seed"`
	File      string      `json:"file"`
	Over      bool        `json:"over"`   // nothing more to do in this fight
	Ending    string      `json:"ending"` // how the run ended, if it has
	Won       bool        `json:"won"`
	Round     int         `json:"round"`
	Health    int         `json:"health"`
	MaxHealth int         `json:"maxHealth"`
	Block     int         `json:"block"`
	Exertion  int         `json:"exertion"`
	BarSize   int         `json:"barSize"`
	NextBar   int         `json:"nextBar"` // where the bar would be next turn if you stopped now
	Blocked   int         `json:"blocked"`
	Winded    bool        `json:"winded"`
	Auras     []auraView  `json:"auras"` // yours
	Enemies   []enemyView `json:"enemies"`
	Sheds     int         `json:"sheds"`  // which card in your hand ending your turn now would clear, or -1
	Search    []deckView  `json:"search"` // what's in your draw pile, in no order
	Hand      []cardView  `json:"hand"`
	Draw      []string    `json:"draw"` // sorted, so it doesn't give away the order
	Discard   []string    `json:"discard"`
	Graveyard []string    `json:"graveyard"`
	Log       []string    `json:"log"`
	News      int         `json:"news"` // how many of the log's lines are from the last thing you did
	Hits      []hitView   `json:"hits"` // what to show from it

	Attention    int                 `json:"attention"`
	Quick        bool                `json:"quick"` // whether you still have your quick action
	CanRummage   bool                `json:"canRummage"`
	RummageNoise int                 `json:"rummageNoise"`
	Weight       int                 `json:"weight"`
	Load         int                 `json:"load"`
	Satchel      []itemView          `json:"satchel"` // on show
	Bag          int                 `json:"bag"`     // how many aren't
	Belt         []cardView          `json:"belt"`
	Baggage      []itemView          `json:"baggage"`
	Applied      map[sim.Slot]string `json:"applied"`
	Deck         []deckView          `json:"deck"` // what it's made of, and never the order

	Place       *placeView     `json:"place"` // nothing, unless you're in a dungeon
	Fight       int            `json:"fight"` // which one you're on, from 1
	FightCount  int            `json:"fightCount"`
	Between     bool           `json:"between"`
	Camp        []campChoice   `json:"camp"` // what you can do between fights
	Strains     int            `json:"strains"`
	ExhaustedAt int            `json:"exhaustedAt"` // how many Strains turn into Exhaustion
	Exhaustion  int            `json:"exhaustion"`
	Warning     string         `json:"warning"`   // how winning this fight could exhaust you
	Toughness   int            `json:"toughness"` // your maximum health, before Exhaustion
	NextLevel   int            `json:"nextLevel"` // of attention
	Ambush      int            `json:"ambush"`    // extra enemies waiting in the next fight
	Adventurer  sim.Adventurer `json:"adventurer"`
	Class       sim.Class      `json:"class"`
	CanAbility  bool           `json:"canAbility"`
	Nimble      bool           `json:"nimble"`      // the next item you take is silent
	CanContinue bool           `json:"canContinue"` // there's a saved run to go back to

	Offer []offerView `json:"offer"` // techniques you could learn
	Found []foundView `json:"found"` // gear that's lying here

	Choice headless.Choice `json:"choice"` // what this run was started with
	options
}

// options is everything you can choose from before a run.
type options struct {
	Fights      []option `json:"fights"`
	Adventurers []option `json:"adventurers"`
	Weapons     []option `json:"weapons"`
	Offhands    []option `json:"offhands"`
}

// campChoice is a button, and the line it sends.
type campChoice struct {
	Name string        `json:"name"`
	Note string        `json:"note"`
	Key  string        `json:"key"`
	Line headless.Line `json:"line"`
}

type option struct {
	ID   any    `json:"id"`
	Name string `json:"name"`
}

type enemyView struct {
	At        sim.Square  `json:"at"`
	ID        sim.EnemyID `json:"id"`
	Name      string      `json:"name"`
	Health    int         `json:"health"`
	MaxHealth int         `json:"maxHealth"`
	Plan      string      `json:"plan"`
	Auras     []auraView  `json:"auras"`
}

type auraView struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Stacks int    `json:"stacks"` // 0 if it never stacks
	Left   int    `json:"left"`   // turns, or 0 for the rest of the fight
}

type cardView struct {
	ID         sim.CardID   `json:"id"`
	Name       string       `json:"name"`
	Text       string       `json:"text"`
	Cost       int          `json:"cost"`
	Class      string       `json:"class"`   // whose it is, and if they learned it
	NextBar    int          `json:"nextBar"` // if you played this and then stopped
	Negative   bool         `json:"negative"`
	Clears     bool         `json:"clears"` // by discarding others
	Targeted   bool         `json:"targeted"`
	Playable   bool         `json:"playable"`
	Overexerts bool         `json:"overexerts"` // even with nobody in the way
	Bonus      int          `json:"bonus"`      // extra damage it would do now
	Targets    []targetView `json:"targets"`    // the enemies it can be aimed at now
	Item       bool         `json:"item"`       // uses your quick action instead of exertion
	Slots      []sim.Slot   `json:"slots"`      // the gear it can be applied to now
	Ways       []wayView    `json:"ways"`       // what you can choose to do with it
}

// wayView is one of the things a card can do, if you have to choose.
type wayView struct {
	Way   sim.Way `json:"way"`
	Text  string  `json:"text"`
	Finds int     `json:"finds"` // how many cards you choose, if it's for finding some
	Works bool    `json:"works"` // it would do something now
}

// deckView is every copy of a card in your deck that came from the same place.
type deckView struct {
	ID       sim.CardID `json:"id"`
	Name     string     `json:"name"`
	Text     string     `json:"text"`
	Cost     int        `json:"cost"`
	Negative bool       `json:"negative"`
	Item     bool       `json:"item"`
	Class    string     `json:"class"` // whose it is, and if they learned it
	Lasts    bool       `json:"lasts"` // from fight to fight, so clearing it is for good
	From     string     `json:"from"`
	Count    int        `json:"count"`
	Cleared  int        `json:"cleared"`
}

// offerView is a technique you could learn, and what it could replace.
type offerView struct {
	deckView
	Replaces []replaceView `json:"replaces"`
}

type replaceView struct {
	deckView
	Why string `json:"why"` // it can't be, or nothing if it can
}

// foundView is gear you could use, and what you'd leave behind for it.
type foundView struct {
	gearView
	Instead *gearView `json:"instead"` // nothing, if you have nothing there
}

type gearView struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Cards []deckView `json:"cards"`
}

func viewGear(g sim.Gear) gearView {
	return gearView{g.ID, g.Name(), list(sim.Together(g.Cards), viewDeck)}
}

type itemView struct {
	ID     sim.CardID `json:"id"`
	Name   string     `json:"name"`
	Text   string     `json:"text"`
	Noise  int        `json:"noise"`
	Weight int        `json:"weight"`
	Drops  bool       `json:"drops"` // you could drop it now
}

type targetView struct {
	At         sim.Square `json:"at"`
	Cost       int        `json:"cost"` // including reach
	NextBar    int        `json:"nextBar"`
	Overexerts bool       `json:"overexerts"`
	Loses      int        `json:"loses"` // health
	Dies       bool       `json:"dies"`
}

func (s *server) view() view {
	r := s.session.Run
	f := r.Fight
	exploring := r.Dungeon != nil && f.Outcome == sim.Won // even once you've left
	v := view{
		Seed: s.session.Seed, File: s.session.File, Log: append([]string{}, s.log...), News: s.news, Hits: append([]hitView{}, s.hits...),
		Choice: s.session.Choice, options: allOptions(), CanContinue: s.canContinue(),

		Fight: r.Number, FightCount: r.Fights(), Between: r.Between() || exploring, Camp: s.camp(), Place: placeOf(r),
		Over:   f.Outcome != sim.Ongoing || r.Outcome != sim.Ongoing || s.session.Crashed != nil,
		Ending: ending(r), Won: r.Outcome == sim.Won,

		Adventurer: r.Adventurer.Kind(), Class: r.Adventurer.Kind().Class.Kind(), Health: r.Health, MaxHealth: r.MaxHealth(),
		Strains: r.Strains(), ExhaustedAt: sim.ExhaustedAt, Exhaustion: r.Exhaustion(), Warning: warning(r), Toughness: r.Toughness, Attention: r.Attention, NextLevel: r.NextLevel(),
		Auras: auraViews(r.Auras()), Weight: r.Weight(), Load: sim.ComfortableLoad, Baggage: itemViews(r.Baggage), Deck: list(r.Deck(), viewDeck),

		Round: f.Round, BarSize: sim.BarSize, Quick: !f.QuickUsed, Nimble: f.Nimble,
		CanAbility: f.Check(sim.Command{Kind: sim.UseAbility}) == nil,
		CanRummage: f.Check(sim.Command{Kind: sim.Rummage}) == nil, RummageNoise: f.RummageNoise(),
		Enemies: []enemyView{}, Hand: []cardView{}, Belt: []cardView{}, Applied: map[sim.Slot]string{},
	}
	v.Offer = list(r.Offer, func(id sim.CardID) offerView {
		g := r.GearFor(id)
		if g == nil {
			return offerView{deckView: viewDeck(sim.DeckEntry{Card: id, From: "Not for anything you have"}), Replaces: []replaceView{}}
		}
		return offerView{
			deckView: viewDeck(sim.DeckEntry{Card: id, From: g.Name()}),
			Replaces: list(g.Cards, func(held sim.Card) replaceView {
				shown := replaceView{deckView: viewDeck(sim.DeckEntry{Card: held.ID, From: g.Name(), Count: 1})}
				if err := r.Check(sim.Command{Kind: sim.Learn, Item: id, Replace: held.ID}); err != nil {
					shown.Why = err.Error()
				}
				return shown
			}),
		}
	})
	v.Found = []foundView{}
	if r.Dungeon != nil {
		v.Found = list(r.Dungeon.GearHere(), func(g sim.Gear) foundView {
			found := foundView{gearView: viewGear(g)}
			if i := slices.IndexFunc(r.Worn, func(w sim.Gear) bool { return w.Slot == g.Slot }); i >= 0 {
				had := viewGear(r.Worn[i])
				found.Instead = &had
			}
			return found
		})
	}
	if r.FightsLeft() {
		v.Ambush = r.NextAmbush()
	}
	for i, card := range r.Belt {
		v.Belt = append(v.Belt, s.card(card, sim.Command{Kind: sim.UseBelt, Index: i}))
	}
	for i, item := range v.Baggage {
		drop, putDown := sim.Command{Kind: sim.DropItem, Item: item.ID}, sim.Command{Kind: sim.PutDown, Item: item.ID}
		v.Baggage[i].Drops = r.Check(drop) == nil || r.Check(putDown) == nil
	}
	if v.Between {
		v.showPacked(r)
	} else {
		s.showFight(&v)
	}
	return v
}

// showPacked is for between fights: what you've packed, not how the last fight
// ended.
func (v *view) showPacked(r *sim.Run) {
	v.Satchel = itemViews(r.Pack)
	v.Draw, v.Discard, v.Graveyard = []string{}, []string{}, []string{}
	v.Blocked = pips(r.Weight())
	v.Exertion = v.Blocked
}

func (s *server) showFight(v *view) {
	f := s.session.Run.Fight
	v.Block, v.Exertion, v.NextBar, v.Blocked, v.Winded, v.Sheds = f.Block, f.Exertion, f.NextBar(), f.Blocked, f.Winded, f.Sheds()
	v.Satchel, v.Bag = itemViews(f.Satchel), len(f.Bag)
	v.Draw, v.Discard, v.Graveyard = names(f.Draw), names(f.Discard), names(f.Graveyard)
	for _, e := range f.Enemies {
		v.Enemies = append(v.Enemies, enemyView{
			At: e.At, ID: e.ID, Name: e.Name(), Health: e.Health, MaxHealth: e.MaxHealth(),
			Plan: f.Plan(e), Auras: auraViews(f.Auras(e.Subject())),
		})
	}
	v.Search = list(sim.Together(f.Draw), viewDeck)
	for i, card := range f.Hand {
		v.Hand = append(v.Hand, s.card(card, sim.Command{Kind: sim.PlayCard, Index: i}))
	}
	for slot, id := range f.Applied {
		v.Applied[slot] = id.Kind().Name
	}
}

func allOptions() options {
	o := options{
		Fights:      []option{},
		Adventurers: list(sim.Adventurers(), func(a sim.Adventurer) option { return option{a.ID, a.Name + ", " + a.Class.Kind().Name} }),
		Weapons:     list(sim.Weapons(), gearOption),
		Offhands:    list(sim.Offhands(), gearOption),
	}
	for i, k := range sim.Dungeons() {
		o.Fights = append(o.Fights, option{headless.PracticeFight() + i + 1, "Explore: " + k.Name})
	}
	o.Fights = append(o.Fights, option{0, fmt.Sprintf("%d fights in a row", len(sim.Encounters()))})
	for i, e := range sim.Encounters() {
		o.Fights = append(o.Fights, option{i + 1, describe(e)})
	}
	o.Fights = append(o.Fights, option{headless.PracticeFight(), describe(sim.Practice())})
	return o
}

func gearOption(g sim.GearKind) option { return option{g.ID, g.Name} }

// list turns each thing into what the page shows. It's never nil, because the
// page needs a list even if it's empty.
func list[From, To any](from []From, show func(From) To) []To {
	shown := make([]To, 0, len(from))
	for _, each := range from {
		shown = append(shown, show(each))
	}
	return shown
}

func describe(e sim.Encounter) string {
	var names []string
	for _, enemy := range e.Enemies {
		names = append(names, enemy.Name())
	}
	return e.Name + ": " + strings.Join(names, ", ")
}

// camp lists what you can do between fights, and what each choice costs.
func (s *server) camp() []campChoice {
	r := s.session.Run
	choices := []campChoice{}
	if !r.Between() {
		return choices
	}
	rest := "Silent, because you're at a shrine"
	if noise := r.RestNoise(); noise > 0 {
		rest = fmt.Sprintf("Adds %d attention", noise)
	}
	if n := r.Strains(); n > 0 {
		rest = fmt.Sprintf("Clears 1 of your %d Strain. %s", n, rest)
	}
	taking, eating := false, false
	for _, c := range r.Legal() {
		choice := campChoice{Line: headless.Record(r.Fight, c), Key: choiceKeys[c.Kind]}
		switch c.Kind {
		case sim.Step, sim.PutDown, sim.Learn, sim.Refuse, sim.Wear:
			continue // those are on the map, next to what you're carrying, and in a window of their own
		case sim.BashDoor, sim.PickUp, sim.Pray, sim.Wait, sim.UseStairs:
			choice.Name, choice.Note = exploreChoice(r, c)
			if c.Kind == sim.PickUp && taking {
				choice.Key = "" // the key takes one at a time
			}
			taking = taking || c.Kind == sim.PickUp
			if choice.Name == leaving {
				choice.Key = "<" // so holding Enter can't end the run
			}
		case sim.Rest:
			choice.Name, choice.Note = "Rest", rest
		case sim.Eat:
			food := c.Item.Kind()
			choice.Name = "Rest, and eat a " + food.Name
			choice.Note = fmt.Sprintf("Puts %d Well Rested in your deck. %s", food.Rested, rest)
			if eating {
				choice.Key = "" // the key eats the first thing on the list
			}
			eating = true
		case sim.TakeIdol:
			weight := sim.Idol.Kind().Weight
			choice.Name = "Take the golden idol"
			choice.Note = fmt.Sprintf("Weighs %d, so %d of your exertion bar would be blocked. Get it out for a better win",
				weight, pips(r.Weight()+weight))
		case sim.NextFight:
			choice.Name = fmt.Sprintf("Go on to fight %d of %d", r.Number+1, r.Fights())
			choice.Note = fmt.Sprintf("Adds %d attention", sim.FightNoise)
			if r.IdolHere {
				choice.Note += ". The idol stays here"
			}
			if len(r.Offer) > 0 {
				choice.Note += ". You'd lose the chance to learn something"
			}
		}
		choices = append(choices, choice)
	}
	return choices
}

// warning says if the Strains you'd win with would exhaust you.
func warning(r *sim.Run) string {
	for more, how := range []string{"If you won now,", "If you won by overexerting yourself,"} {
		switch exhausts, kills := r.WouldExhaust(more); {
		case kills:
			return how + " you'd die of exhaustion"
		case exhausts:
			return how + " you'd be exhausted"
		}
	}
	return ""
}

// ending says how the run went, or nothing if it isn't over.
func ending(r *sim.Run) string {
	switch {
	case r.Outcome == sim.Ongoing:
		return ""
	case r.Outcome == sim.Won && r.OneFight():
		return fmt.Sprintf("You won with %d health left.", r.Health)
	case r.Outcome == sim.Won && r.HasIdol():
		return fmt.Sprintf("You got out with the golden idol, and %d health left. A great run!", r.Health)
	case r.Outcome == sim.Won:
		return fmt.Sprintf("You got out alive with %d health left. Next time, get the idol out too.", r.Health)
	case r.Dungeon != nil && r.Dungeon.Keeper != nil && r.Dungeon.Keeper.At == r.Dungeon.At:
		return "The whole dungeon heard you, and the Keeper caught you."
	case r.Dungeon == nil && r.Attention >= sim.HuntAt:
		return "The whole dungeon heard you, and the Keeper came."
	case r.Fight.Outcome == sim.Won:
		return "You won the fight, but died of exhaustion."
	case r.Dungeon != nil:
		return fmt.Sprintf("You died in the %s, on floor %d.", strings.ToLower(r.Dungeon.Floor().Name), r.Dungeon.Depth+1)
	}
	return fmt.Sprintf("You died in fight %d of %d.", r.Number, r.Fights())
}

// card describes a card, and works out what you could do with it right now.
func (s *server) card(held sim.Card, use sim.Command) cardView {
	f, card := s.session.Run.Fight, held.Kind()
	c := cardView{
		ID: held.ID, Name: card.Name, Text: card.Text, Cost: card.Cost, Class: classOf(card), NextBar: f.NextBarAfter(held, sim.Square{}),
		Negative: card.Negative(), Clears: card.ClearedByDiscarding(), Targeted: card.Targeted, Item: card.Item(),
		Overexerts: card.Play != nil && f.WouldOverexert(held, sim.Square{}),
		Bonus:      f.AttackBonus(held),
		Targets:    []targetView{}, Slots: []sim.Slot{}, Ways: []wayView{},
	}
	switch {
	case card.Choose.Ways() != nil:
		for _, w := range card.Choose.Ways() {
			c.Ways = append(c.Ways, wayView{Way: w, Text: card.Choose.Describe(w), Works: f.CanChoose(card.Choose, w) == nil})
			if w == sim.Find {
				c.Ways[len(c.Ways)-1].Finds = f.Finds(card.Choose)
			}
		}
		c.Playable = slices.ContainsFunc(c.Ways, func(w wayView) bool { return w.Works })
	case card.Targeted:
		for _, e := range f.Enemies {
			use.Target = e.At
			if f.Check(use) == nil {
				loses := f.Forecast(held, e.At)[e.At]
				c.Targets = append(c.Targets, targetView{e.At, f.Cost(held, e.At), f.NextBarAfter(held, e.At), f.WouldOverexert(held, e.At), loses, loses == e.Health})
			}
		}
		c.Playable = len(c.Targets) > 0
	case card.AppliesTo != nil:
		for _, slot := range f.ApplyTo(held) {
			use.On = slot
			if f.Check(use) == nil {
				c.Slots = append(c.Slots, slot)
			}
		}
		c.Playable = len(c.Slots) > 0
	default:
		c.Playable = f.Check(use) == nil
	}
	return c
}

func auraViews(auras []sim.AuraOn) []auraView {
	return list(auras, func(a sim.AuraOn) auraView {
		v := auraView{Name: a.Name, Text: a.Text, Stacks: a.Stacks, Left: a.Left}
		if a.MaxStacks == 1 {
			v.Stacks = 0
		}
		return v
	})
}

// classOf is whose card it is, if only one class uses it.
func classOf(card sim.CardKind) string {
	name := card.Class.Kind().Name
	if card.Technique {
		name += " technique"
	}
	return name
}

func viewDeck(e sim.DeckEntry) deckView {
	card, from := e.Card.Kind(), e.From
	if from == "" {
		from = "Added this fight"
	}
	return deckView{ID: e.Card, Class: classOf(card), Lasts: card.Lasts, Name: card.Name, Text: card.Text, Cost: card.Cost, Negative: card.Negative(), Item: card.Item(),
		From: from, Count: e.Count, Cleared: e.Cleared}
}

func itemViews(pile []sim.Card) []itemView {
	return list(pile, func(item sim.Card) itemView {
		card := item.Kind()
		return itemView{ID: item.ID, Name: card.Name, Text: card.Text, Noise: card.Noise, Weight: card.Weight}
	})
}

func names(pile []sim.Card) []string {
	ns := list(pile, func(card sim.Card) string { return card.Kind().Name })
	slices.Sort(ns)
	return ns
}
