// Package player is the game as the player knows it: what they can see, what they
// remember, and what they could do. It works out no rules, and never tells anyone
// what the player couldn't know. Everything that shows the game starts here, so no
// two of them can disagree.
package player

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"knifedrop/sim"
)

// View is everything the player knows. Anything that shows the game can be drawn
// from this alone.
type View struct {
	Over       bool       `json:"over"`   // nothing more to do in this fight
	Ending     string     `json:"ending"` // how the run ended, if it has
	Won        bool       `json:"won"`
	Round      int        `json:"round"`
	Health     int        `json:"health"`
	MaxHealth  int        `json:"maxHealth"`
	Loses      int        `json:"loses"` // health, if you ended your turn now
	Dies       bool       `json:"dies"`  // if you ended your turn now
	Block      int        `json:"block"`
	Exertion   int        `json:"exertion"`
	BarSize    int        `json:"barSize"`
	NextBar    int        `json:"nextBar"` // where the bar would be next turn if you stopped now
	Blocked    int        `json:"blocked"`
	Winded     bool       `json:"winded"`
	Auras      []Aura     `json:"auras"` // yours
	Enemies    []Enemy    `json:"enemies"`
	Ranks      int        `json:"ranks"`      // how many there are, if enemies stand in single file, or 0
	FrontRanks int        `json:"frontRanks"` // how many of them can reach you
	Waiting    []string   `json:"waiting"`    // behind them, until there's room
	Sheds      int        `json:"sheds"`      // which card in your hand ending your turn now would clear, or -1
	Search     []DeckCard `json:"search"`     // what's in your draw pile, in no order
	Hand       []Card     `json:"hand"`
	Draw       []string   `json:"draw"` // sorted, so it doesn't give away the order
	Discard    []string   `json:"discard"`
	Graveyard  []string   `json:"graveyard"`

	Attention    int                 `json:"attention"`
	Quick        bool                `json:"quick"` // whether you still have your quick action
	CanRummage   bool                `json:"canRummage"`
	RummageNoise int                 `json:"rummageNoise"`
	Weight       int                 `json:"weight"`
	Load         int                 `json:"load"`
	Pack         []Item              `json:"pack"`     // sorted in a fight, so it doesn't give away what you'd find first
	Rummaged     []Item              `json:"rummaged"` // you have to choose one of these now, or none
	Aside        []Item              `json:"aside"`    // joins your hand next turn
	Belt         []Card              `json:"belt"`
	Baggage      []Item              `json:"baggage"`
	Applied      map[sim.Slot]string `json:"applied"`
	Deck         []DeckCard          `json:"deck"` // what it's made of, and never the order

	Place       *Place         `json:"place"` // nothing, unless you're in a dungeon
	Row         *Row           `json:"row"`   // nothing, unless the dungeon's made of cards
	Fight       int            `json:"fight"` // which one you're on, from 1
	FightCount  int            `json:"fightCount"`
	Between     bool           `json:"between"`
	Choices     []Choice       `json:"-"` // what you can do between fights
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

	Offer []Offer `json:"offer"` // techniques you could learn
	Found []Found `json:"found"` // gear that's lying here
}

type Enemy struct {
	At        sim.Square  `json:"at"`
	ID        sim.EnemyID `json:"id"`
	Name      string      `json:"name"`
	Health    int         `json:"health"`
	MaxHealth int         `json:"maxHealth"`
	Plan      string      `json:"plan"`
	Auras     []Aura      `json:"auras"`
}

type Aura struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Stacks int    `json:"stacks"` // 0 if it never stacks
	Left   int    `json:"left"`   // turns, or 0 for the rest of the fight
}

type Card struct {
	ID         sim.CardID `json:"id"`
	Name       string     `json:"name"`
	Text       string     `json:"text"`
	Cost       int        `json:"cost"`
	Class      string     `json:"class"`   // whose it is, and if they learned it
	NextBar    int        `json:"nextBar"` // if you played this and then stopped
	Negative   bool       `json:"negative"`
	Clears     bool       `json:"clears"` // by discarding others
	Targeted   bool       `json:"targeted"`
	Playable   bool       `json:"playable"`
	Overexerts bool       `json:"overexerts"` // even with nobody in the way
	Bonus      int        `json:"bonus"`      // extra damage it would do now
	Targets    []Target   `json:"targets"`    // the enemies it can be aimed at now
	Item       bool       `json:"item"`       // uses your quick action instead of exertion
	Uses       int        `json:"uses"`       // how many are left, or 0 if it only ever had one
	Slots      []sim.Slot `json:"slots"`      // the gear it can be applied to now
	Ways       []Way      `json:"ways"`       // what you can choose to do with it
}

// Way is one of the things a card can do, if you have to choose.
type Way struct {
	Way   sim.Way `json:"way"`
	Text  string  `json:"text"`
	Finds int     `json:"finds"` // how many cards you choose, if it's for finding some
	Works bool    `json:"works"` // it would do something now
}

// DeckCard is every copy of a card in your deck that came from the same place.
type DeckCard struct {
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

// Offer is a technique you could learn, and what it could replace.
type Offer struct {
	DeckCard
	Replaces []Replace `json:"replaces"`
}

type Replace struct {
	DeckCard
	Why string `json:"why"` // it can't be, or nothing if it can
}

// Found is gear you could use, and what you'd leave behind for it.
type Found struct {
	Gear
	Instead *Gear `json:"instead"` // nothing, if you have nothing there
}

type Gear struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Cards []DeckCard `json:"cards"`
}

func viewGear(g sim.Gear) Gear {
	return Gear{g.ID, g.Name(), list(sim.Together(g.Cards), viewDeck)}
}

type Item struct {
	ID     sim.CardID `json:"id"`
	Name   string     `json:"name"`
	Text   string     `json:"text"`
	Uses   int        `json:"uses"` // how many are left, or 0 if it only ever had one
	Weight int        `json:"weight"`
	Drops  bool       `json:"drops"` // you could drop it now
}

type Target struct {
	At         sim.Square `json:"at"`
	Cost       int        `json:"cost"` // including reach
	NextBar    int        `json:"nextBar"`
	Overexerts bool       `json:"overexerts"`
	Loses      int        `json:"loses"` // health
	Dies       bool       `json:"dies"`
}

// Look is how things stand now.
func Look(r *sim.Run) View {
	f := r.Fight
	exploring := (r.Dungeon != nil || r.Delve != nil) && f.Outcome == sim.Won // even once you've left
	v := View{
		Fight: r.Number, FightCount: r.Fights(), Between: r.Between() || exploring, Choices: choices(r), Place: placeOf(r), Row: rowOf(r),
		Over:   f.Outcome != sim.Ongoing || r.Outcome != sim.Ongoing,
		Ending: ending(r), Won: r.Outcome == sim.Won,

		Adventurer: r.Adventurer.Kind(), Class: r.Adventurer.Kind().Class.Kind(), Health: r.Health, MaxHealth: r.MaxHealth(),
		Strains: r.Strains(), ExhaustedAt: sim.ExhaustedAt, Exhaustion: r.Exhaustion(), Warning: warning(r), Toughness: r.Toughness, Attention: r.Attention, NextLevel: r.NextLevel(),
		Auras: aurasOf(r.Auras()), Weight: r.Weight(), Load: sim.ComfortableLoad, Baggage: itemsOf(r.Baggage), Deck: list(r.Deck(), viewDeck),

		Round: f.Round, BarSize: sim.BarSize, Quick: !f.QuickUsed,
		CanAbility: f.Check(sim.Command{Kind: sim.UseAbility}) == nil,
		CanRummage: f.Check(sim.Command{Kind: sim.Rummage}) == nil, RummageNoise: f.RummageNoise(),
		Rummaged: []Item{}, Aside: []Item{}, Enemies: []Enemy{}, Waiting: []string{}, Hand: []Card{}, Belt: []Card{}, Applied: map[sim.Slot]string{},
	}
	v.Offer = list(r.Offer, func(id sim.CardID) Offer {
		g := r.GearFor(id)
		if g == nil {
			return Offer{DeckCard: viewDeck(sim.DeckEntry{Card: id, From: "Not for anything you have"}), Replaces: []Replace{}}
		}
		return Offer{
			DeckCard: viewDeck(sim.DeckEntry{Card: id, From: g.Name()}),
			Replaces: list(g.Cards, func(held sim.Card) Replace {
				shown := Replace{DeckCard: viewDeck(sim.DeckEntry{Card: held.ID, From: g.Name(), Count: 1})}
				if err := r.Check(sim.Command{Kind: sim.Learn, Item: id, Replace: held.ID}); err != nil {
					shown.Why = err.Error()
				}
				return shown
			}),
		}
	})
	v.Found = []Found{}
	if r.Dungeon != nil {
		v.Found = list(r.Dungeon.GearHere(), func(g sim.Gear) Found {
			found := Found{Gear: viewGear(g)}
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
		v.Belt = append(v.Belt, cardOf(f, card, sim.Command{Kind: sim.UseBelt, Index: i}))
	}
	for i, item := range v.Baggage {
		drop, putDown := sim.Command{Kind: sim.DropItem, Item: item.ID}, sim.Command{Kind: sim.PutDown, Item: item.ID}
		v.Baggage[i].Drops = r.Check(drop) == nil || r.Check(putDown) == nil
	}
	if v.Between {
		v.showPacked(r)
	} else {
		v.showFight(f)
	}
	if r.Delve != nil || v.Ranks > 0 {
		v.speakOfRanks()
	}
	return v
}

// speakOfRanks changes what cards say, for fights in single file.
func (v *View) speakOfRanks() {
	for _, cards := range [][]Card{v.Hand, v.Belt} {
		for i, c := range cards {
			cards[i].Text = c.ID.Kind().TextInRanks()
		}
	}
	for _, items := range [][]Item{v.Pack, v.Rummaged, v.Aside, v.Baggage} {
		for i, item := range items {
			items[i].Text = item.ID.Kind().TextInRanks()
		}
	}
	for i := range v.Offer {
		v.Offer[i].Text = v.Offer[i].ID.Kind().TextInRanks()
		for j, held := range v.Offer[i].Replaces {
			v.Offer[i].Replaces[j].Text = held.ID.Kind().TextInRanks()
		}
	}
	for _, cards := range [][]DeckCard{v.Deck, v.Search} {
		for i, c := range cards {
			cards[i].Text = c.ID.Kind().TextInRanks()
		}
	}
}

// showPacked is for between fights: what you've packed, not how the last fight
// ended.
func (v *View) showPacked(r *sim.Run) {
	v.Pack = itemsOf(r.Pack)
	v.Draw, v.Discard, v.Graveyard = []string{}, []string{}, []string{}
	v.Blocked = pips(r.Weight())
	v.Exertion = v.Blocked
}

func (v *View) showFight(f *sim.Fight) {
	v.Block, v.Exertion, v.NextBar, v.Blocked, v.Winded, v.Sheds = f.Block, f.Exertion, f.NextBar(), f.Blocked, f.Winded, f.Sheds()
	v.Loses, v.Dies = f.IfYouStop()
	v.Rummaged, v.Aside, v.Pack = itemsOf(f.Found()), itemsOf(f.Aside), itemsOf(f.Bag[f.OnShow:])
	slices.SortFunc(v.Pack, func(a, b Item) int { return cmp.Or(cmp.Compare(a.Name, b.Name), a.Uses-b.Uses) })
	v.Draw, v.Discard, v.Graveyard = names(f.Draw), names(f.Discard), names(f.Graveyard)
	for _, e := range f.Enemies {
		if e.At.Ranked() {
			v.Ranks, v.FrontRanks = sim.Ranks, sim.FrontRanks
		}
		if e.At.Waiting() {
			v.Waiting = append(v.Waiting, e.Name())
			continue
		}
		v.Enemies = append(v.Enemies, Enemy{
			At: e.At, ID: e.ID, Name: e.Name(), Health: e.Health, MaxHealth: e.MaxHealth(),
			Plan: f.Plan(e), Auras: aurasOf(f.Auras(e.Subject())),
		})
	}
	v.Search = list(sim.Together(f.Draw), viewDeck)
	for i, card := range f.Hand {
		v.Hand = append(v.Hand, cardOf(f, card, sim.Command{Kind: sim.PlayCard, Index: i}))
	}
	for slot, id := range f.Applied {
		v.Applied[slot] = id.Kind().Name
	}
}

// list turns each thing into what's shown. It's never nil, so it's an empty list as
// JSON, and not a null.
func list[From, To any](from []From, show func(From) To) []To {
	shown := make([]To, 0, len(from))
	for _, each := range from {
		shown = append(shown, show(each))
	}
	return shown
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
	case r.Delve != nil:
		return delveEnding(r)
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

// cardOf describes a card, and works out what you could do with it right now.
func cardOf(f *sim.Fight, held sim.Card, use sim.Command) Card {
	card := held.Kind()
	c := Card{
		ID: held.ID, Name: card.Name, Text: card.Text, Cost: card.Cost, Class: classOf(card), NextBar: f.NextBarAfter(held, sim.Square{}),
		Negative: card.Negative(), Clears: card.ClearedByDiscarding(), Targeted: card.Targeted, Item: card.Item(), Uses: usesOf(held),
		Overexerts: card.Play != nil && f.WouldOverexert(held, sim.Square{}),
		Bonus:      f.AttackBonus(held),
		Targets:    []Target{}, Slots: []sim.Slot{}, Ways: []Way{},
	}
	switch {
	case card.Choose.Ways() != nil:
		for _, w := range card.Choose.Ways() {
			c.Ways = append(c.Ways, Way{Way: w, Text: card.Choose.Describe(w), Works: f.CanChoose(card.Choose, w) == nil})
			if w == sim.Find {
				c.Ways[len(c.Ways)-1].Finds = f.Finds(card.Choose)
			}
		}
		c.Playable = slices.ContainsFunc(c.Ways, func(w Way) bool { return w.Works })
	case card.Targeted:
		for _, e := range f.Enemies {
			use.Target = e.At
			if f.Check(use) == nil {
				loses := f.Forecast(held, e.At)[e.At]
				c.Targets = append(c.Targets, Target{e.At, f.Cost(held, e.At), f.NextBarAfter(held, e.At), f.WouldOverexert(held, e.At), loses, loses == e.Health})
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

func aurasOf(auras []sim.AuraOn) []Aura {
	return list(auras, func(a sim.AuraOn) Aura {
		v := Aura{Name: a.Name, Text: a.Text, Stacks: a.Stacks, Left: a.Left}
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

func viewDeck(e sim.DeckEntry) DeckCard {
	card, from := e.Card.Kind(), e.From
	if from == "" {
		from = "Added this fight"
	}
	return DeckCard{ID: e.Card, Class: classOf(card), Lasts: card.Lasts, Name: card.Name, Text: card.Text, Cost: card.Cost, Negative: card.Negative(), Item: card.Item(),
		From: from, Count: e.Count, Cleared: e.Cleared}
}

func itemsOf(pile []sim.Card) []Item {
	return list(pile, func(item sim.Card) Item {
		card := item.Kind()
		return Item{ID: item.ID, Name: card.Name, Text: card.Text, Uses: usesOf(item), Weight: card.Weight}
	})
}

// usesOf is only for items that started with several, because the rest say nothing.
func usesOf(item sim.Card) int {
	if item.Kind().Charges == 0 {
		return 0
	}
	return item.UsesLeft()
}

func names(pile []sim.Card) []string {
	ns := list(pile, func(card sim.Card) string { return card.Kind().Name })
	slices.Sort(ns)
	return ns
}
