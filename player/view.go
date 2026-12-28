// Package player is the game as the player knows it: what they can see, what they
// remember, and what they could do. It works out no rules, and never tells anyone
// what the player couldn't know. Everything that shows the game starts here, so no
// two of them can disagree.
package player

import (
	"cmp"
	"fmt"
	"slices"

	"knifedrop/sim"
)

// View is everything the player knows. Anything that shows the game can be drawn
// from this alone.
type View struct {
	Over       bool        `json:"over"`   // nothing more to do in this fight
	Ending     string      `json:"ending"` // how the run ended, if it has
	Won        bool        `json:"won"`
	Round      int         `json:"round"`
	Health     int         `json:"health"`
	MaxHealth  int         `json:"maxHealth"`
	Loses      int         `json:"loses"`  // health, if you ended your turn now
	Dies       bool        `json:"dies"`   // if you ended your turn now
	Dodges     sim.Dodging `json:"dodges"` // if you ended your turn now. All 0 if you wouldn't dodge anything
	Footing    sim.Footing `json:"footing"`
	Block      int         `json:"block"`     // all of it
	KeptBlock  int         `json:"keptBlock"` // how much of that is permanent
	Exertion   int         `json:"exertion"`
	BarSize    int         `json:"barSize"`
	Locked     int         `json:"locked"`  // how many of its pips you can't use, from overexerting
	Locks      int         `json:"locks"`   // how many more overexerting would lock, if it kills nobody
	NextBar    int         `json:"nextBar"` // where the bar would be next turn if you stopped now
	NextLocked int         `json:"nextLocked"`
	Winded     bool        `json:"winded"`
	Auras      []Aura      `json:"auras"`  // yours
	Chains     []Chain     `json:"chains"` // the ones you've started this turn
	Enemies    []Enemy     `json:"enemies"`
	Coming     []int       `json:"coming"`     // how much they'll hit for on each of the next few turns, from this one. This turn's is only what would get through to you
	Ranks      int         `json:"ranks"`      // how many there are
	FrontRanks int         `json:"frontRanks"` // how many of them can reach you
	BackRanks  int         `json:"backRanks"`  // how many are far enough away to aim or cast from
	Waiting    []string    `json:"waiting"`    // behind them, until there's room
	GettingUp  []string    `json:"gettingUp"`  // who you've beaten, but will be back next turn
	Placed     []Placed    `json:"placed"`     // the cards you've put in the line, from the front
	Search     []DeckCard  `json:"search"`     // what's in your draw pile, in no order
	Hand       []Card      `json:"hand"`
	Draw       []string    `json:"draw"` // sorted, so it doesn't give away the order
	Discard    []string    `json:"discard"`
	Graveyard  []string    `json:"graveyard"`

	Log Log `json:"log"` // what's happened so far

	Threat      int  `json:"threat"`
	UsedItem    bool `json:"usedItem"` // this turn
	UsedAbility bool `json:"usedAbility"`

	Slots    int        `json:"slots"` // for equipment you start each fight with. In a fight, you can have more on
	Equipped []Card     `json:"equipped"`
	Pack     []Card     `json:"pack"`     // the rest of your equipment, between fights. It's playable if you could put it in a slot now
	CanMerge bool       `json:"canMerge"` // you have enough spares for a star
	Deck     []DeckCard `json:"deck"`     // what it's made of, and never the order

	Row            *Row       `json:"row"` // nothing, if it's only a fight that was set up by hand
	Between        bool       `json:"between"`
	Choices        []Choice   `json:"-"` // what you can do between fights
	Strains        int        `json:"strains"`
	ExhaustedAt    int        `json:"exhaustedAt"` // how many Strains turn into Exhaustion
	Exhaustion     int        `json:"exhaustion"`
	Warning        string     `json:"warning"`   // how winning this fight could exhaust you
	Toughness      int        `json:"toughness"` // your maximum health, before Exhaustion
	Adventurer     Adventurer `json:"adventurer"`
	AbilityLeft    int        `json:"abilityLeft,omitempty"`
	AbilityTargets []Target   `json:"abilityTargets,omitempty"`
	CanAbility     bool       `json:"canAbility"`

	Class      Class     `json:"class"`
	Others     []Class   `json:"others,omitempty"` // every other class you have a fragment from
	Fragments  []Carried `json:"fragments"`        // the ones you're carrying
	ImbueSlots int       `json:"imbueSlots"`       // for fragments, counting the ones you've used
	Imbued     int       `json:"imbued"`           // how many of those you've used
	Own        []Own     `json:"own"`              // each of your own cards, by itself
	Extra      []Own     `json:"-"`                // the same, for cards you only have until you deal with them

	Memories int `json:"memories"` // to spend
}

type Enemy struct {
	At        sim.Rank    `json:"at"`
	ID        sim.EnemyID `json:"id"`
	Name      string      `json:"name"`
	Health    int         `json:"health"`
	MaxHealth int         `json:"maxHealth"`
	Num       sim.Subject `json:"num"` // to tell it apart from others like it
	Plan      string      `json:"plan"`
	Signs     []sim.Signs `json:"signs"`    // its plan, without words
	Notes     []sim.Note  `json:"notes"`    // what anything it names means
	About     []string    `json:"about"`    // what else there is to know about that
	Lands     int         `json:"lands"`    // how many turns until it does that, counting this one, or 0 if it's not doing anything
	Hits      int         `json:"hits"`     // how hard
	Breaks    int         `json:"breaks"`   // how much more damage would break it, or 0 if nothing can
	FromBack  bool        `json:"fromBack"` // it only works from the back
	Delays    int         `json:"delays"`   // how many times you've delayed it
	Leaves    string      `json:"leaves"`   // what comes of it dying, or nothing
	Shelter   Shelter     `json:"shelter"`  // someone taking hits for it
	Guards    string      `json:"guards"`   // who it's about to guard, or nothing
	Auras     []Aura      `json:"auras"`
}

// Shelter is what's protecting an enemy from your hits, such as someone who's taunting you.
type Shelter struct {
	Percent int    `json:"percent"` // how much less they do, or 0 if nothing is
	From    string `json:"from"`
}

// Describe is what it does, or nothing if there isn't any.
func (s Shelter) Describe() string {
	if s.Percent == 0 {
		return ""
	}
	return fmt.Sprintf("Hits on it do %d%% less damage, because %s protects it", s.Percent, s.From)
}

type Aura struct {
	ID     sim.AuraID  `json:"id"`
	Name   string      `json:"name"`
	Text   string      `json:"text"`
	Sign   sim.Sign    `json:"sign"`
	Stacks int         `json:"stacks"` // 0 if it never stacks
	Left   int         `json:"left"`   // turns, or 0 for the rest of the fight
	Lasts  string      `json:"lasts"`  // how long it's for, in words, or nothing if it's for the rest of the fight
	By     sim.Subject `json:"by"`     // the enemy who gave it, or 0 if it wasn't one
}

// Chain is one you've started. Finish it before your turn ends to earn a card.
type Chain struct {
	Done  []string `json:"done"`
	Left  []string `json:"left"`
	Earns string   `json:"earns"`
}

type Card struct {
	ID   sim.CardID `json:"id"`
	Num  int        `json:"num"` // physical copy
	Name string     `json:"name"`
	Text string     `json:"text"`
	Face
	Super      string           `json:"super"` // what else it does in the ranks it's super effective in, or nothing
	Cost       int              `json:"cost"`
	Negative   bool             `json:"negative"`
	Clears     bool             `json:"clears"`    // by discarding others
	Spare      bool             `json:"spare"`     // you can discard it, to clear another
	BonusCard  bool             `json:"bonusCard"` // it doesn't count towards how many you can hold
	Cheaper    int              `json:"cheaper"`   // how much less it costs than usual, which Cost already counts
	Continues  bool             `json:"continues"` // a chain you've started
	Timely     bool             `json:"timely"`    // now's the moment for it. timely.go says when that is
	Targeted   bool             `json:"targeted"`
	Playable   bool             `json:"playable"`
	Repeats    bool             `json:"repeats"` // doubled by an effect
	Overexerts bool             `json:"overexerts"`
	Bonus      int              `json:"bonus"`            // extra damage it would do now
	Losses     map[sim.Rank]int `json:"losses,omitempty"` // all ranks affected by an unaimed attack
	Targets    []Target         `json:"targets"`          // the enemies it can be aimed at now, from the front, and then any empty ranks
	Item       bool             `json:"item"`
	Quick      bool             `json:"quick"`
	Grant      *DeckCard        `json:"grant,omitempty"`
	Uses       int              `json:"uses"`             // charges remaining on this copy
	Copies     *Copies          `json:"copies,omitempty"` // if it's equipment, between fights
	Absorbs    int              `json:"absorbs"`          // how much breath you'd get back for taking it in yourself, or 0 if you can't
	Strikes    bool             `json:"strikes"`          // it lands on a rank next turn, whoever's there
	Ways       []Way            `json:"ways"`             // what you can choose to do with it

	Then sim.Aftermath `json:"then"` // what it would mean for you, if you don't aim it. Otherwise it's in Targets
}

// Way is one of the things a card can do, if you have to choose.
type Way struct {
	Way   sim.Way   `json:"way"`
	Text  string    `json:"text"`
	Signs sim.Signs `json:"signs"`
	Finds int       `json:"finds"` // how many cards you choose, if it's for finding some
	Works bool      `json:"works"` // it would do something now
}

// DeckCard is every copy of a card in your deck that came from the same place.
type DeckCard struct {
	ID   sim.CardID `json:"id"`
	Name string     `json:"name"`
	Text string     `json:"text"`
	Face
	Super    string  `json:"super"`
	Cost     int     `json:"cost"`
	Negative bool    `json:"negative"`
	Item     bool    `json:"item"`
	Lasts    bool    `json:"lasts"` // from fight to fight, until you use it up or rest it off
	From     string  `json:"from"`
	Count    int     `json:"count"`
	Cleared  int     `json:"cleared"`
	Copies   *Copies `json:"copies,omitempty"` // if it's equipment you could take
}

// Face contains both the readable caption and the underlying effect signs.
type Face struct {
	Critical sim.Description `json:"critical,omitempty"` // awarded in the highlighted positions
	Words    sim.Description `json:"words,omitempty"`
	Signs    []sim.Signs     `json:"signs"`
	Notes    []sim.Note      `json:"notes"` // what anything it names means
	Range    []sim.Rank      `json:"range"` // where it's super effective
	Calls    bool            `json:"calls"` // it's on everyone at once
	Keywords []sim.Keyword   `json:"keywords"`
	Shape    sim.Shape       `json:"shape"`
	Loud     bool            `json:"loud"`

	Stars     int       `json:"stars"`              // from 1
	MostStars int       `json:"mostStars"`          // that it could have
	Fragment  *Fragment `json:"fragment,omitempty"` // the memory it's imbued with, if it is
}

// grownFace is the face of one copy, with its stars and its memory fragment.
func grownFace(k sim.CardKind, g sim.Growth) Face {
	c := faceOf(k)
	c.Stars = min(g.Stars(), k.MostStars())
	if g.Fragment != "" {
		f := fragmentOf(g.Fragment)
		c.Fragment = &f
		c.Notes = append(c.Notes, sim.Note{Name: f.Name, Sign: sim.Sign{Means: sim.SignStarting}, Text: f.Text})
	}
	return c
}

func faceOf(k sim.CardKind) Face {
	notes := append(k.KeywordNotes(), sim.Notes(k.Signs)...)
	if k.Item() && k.Gear.Grants != "" {
		grant := k.Gear.Grants.Kind()
		notes = append(notes, sim.Note{Name: grant.Name, Sign: sim.Sign{Means: sim.SignBonusCard}, Text: grant.Description.String()})
	}
	if k.ChainText != "" && len(k.Description) > 0 {
		notes = append(notes, sim.Note{Name: "Chain", Sign: sim.Sign{Means: sim.SignChaining}, Text: k.ChainText})
	}
	return Face{Words: k.Words(), Keywords: append([]sim.Keyword{}, k.Keywords...), Critical: k.Critical, Signs: linesOf(k.Signs), Notes: notes, Range: append([]sim.Rank{}, k.Range...), Calls: k.Calls(), Shape: k.Shape(), Loud: k.Loud, Stars: 1, MostStars: k.MostStars()}
}

// Stays says whether you keep a card when your turn ends.
func (c Face) Stays() bool {
	return slices.Contains(c.Keywords, sim.Retain) || slices.Contains(c.Keywords, sim.Ethereal)
}

// linesOf is never nil, so it's never a null as JSON.
func linesOf(lines []sim.Signs) []sim.Signs { return append([]sim.Signs{}, lines...) }

type Target struct {
	Others map[sim.Rank]int `json:"others,omitempty"` // collateral damage, by original rank
	Words  sim.Description  `json:"words,omitempty"`  // direct hits against this specific enemy
	At     sim.Rank         `json:"at"`
	Loses  int              `json:"loses"` // health
	Dies   bool             `json:"dies"`
	Breaks bool             `json:"breaks"` // what it's doing
	Super  bool             `json:"super"`  // it's in range, so it gets something extra
	Sets   bool             `json:"sets"`   // there's nobody there, so it waits for someone

	Then sim.Aftermath `json:"then"` // what it would mean for you
}

// Adventurer is who you're playing.
type Adventurer struct {
	Description sim.Description  `json:"description,omitempty"`
	ID          sim.AdventurerID `json:"id"`
	Name        string           `json:"name"`
	Passive     string           `json:"passive"`
	AbilityName string           `json:"abilityName"`
	Ability     string           `json:"ability"`
	Signs       []sim.Signs      `json:"signs"` // what the ability does
}

// Look is how things stand now.
func Look(r *sim.Run) View {
	f := r.Fight
	v := View{
		Between: r.Delve != nil && f.Outcome == sim.Won, Choices: choices(r), Row: rowOf(r), // even once you've left
		Over:   f.Outcome != sim.Ongoing || r.Outcome != sim.Ongoing,
		Ending: ending(r), Won: r.Outcome == sim.Won,

		Adventurer: viewAdventurer(r.Adventurer.Kind()), Health: r.Health, MaxHealth: r.MaxHealth(),
		Strains: r.Strains(), ExhaustedAt: sim.ExhaustedAt, Exhaustion: r.Exhaustion(), Warning: warning(r), Toughness: r.Toughness, Threat: r.Threat,
		Auras: aurasOf(r.Auras()), Deck: list(r.Deck(), viewDeck),

		Round: f.Round, Ranks: sim.Ranks, FrontRanks: sim.FrontRanks, BackRanks: sim.BackRanks, BarSize: sim.BarSize, UsedItem: f.UsedItem, UsedAbility: f.UsedAbility, Slots: r.Slots,
		CanAbility: f.Check(sim.Command{Kind: sim.UseAbility}) == nil,
		Chains:     []Chain{}, Enemies: []Enemy{}, Coming: []int{}, Waiting: []string{}, GettingUp: []string{}, Placed: []Placed{}, Hand: []Card{}, Equipped: []Card{},
	}
	v.Memories = r.Memories
	v.showClasses(r)
	if v.Between { // how the last fight ended doesn't matter now
		v.showLoadout(r)
		v.Draw, v.Discard, v.Graveyard = []string{}, []string{}, []string{}
	} else {
		v.showFight(f)
	}
	return v
}

func (v *View) showFight(f *sim.Fight) {
	v.AbilityLeft = f.AbilityLeft()
	if f.Adventurer.Kind().Active.Targeted {
		v.AbilityTargets = abilityTargets(f)
		v.CanAbility = len(v.AbilityTargets) > 0
	}
	v.Locked, v.Locks, v.NextLocked = f.Locked, f.Locks(), f.NextLocked()
	v.KeptBlock = f.KeptBlock
	v.Block, v.Exertion, v.NextBar, v.Winded = f.Guard(), f.Exertion, f.NextBar(), f.Winded
	turn := f.PreviewTurn()
	v.Loses, v.Dies, v.Dodges, v.Coming = turn.Loses, turn.Dies, turn.Dodges, turn.Coming
	v.Footing = f.Footing()
	v.Log = logOf(f.Log())
	v.Draw, v.Discard, v.Graveyard = names(f.Draw), names(f.Discard), names(f.Graveyard)
	for _, e := range fromTheFront(f) {
		if e.At.Waiting() {
			v.Waiting = append(v.Waiting, e.Name())
			continue
		}
		seen := Enemy{
			At: e.At, ID: e.ID, Name: e.Name(), Health: e.Health, MaxHealth: e.MaxHealth(),
			Num: e.Subject(), Plan: f.Plan(e), Signs: linesOf(f.PlanSigns(e)), Lands: f.Lands(e), Hits: f.Attack(e), Breaks: f.ToBreak(e), FromBack: e.FromBack(), Delays: e.Delays(), Leaves: e.Leaves(), Shelter: shelterOf(f.Shelter(e)), Guards: f.WillGuard(e), Auras: aurasOf(f.Auras(e.Subject())),
		}
		seen.About, seen.Notes = about(seen), sim.Notes(seen.Signs)
		v.Enemies = append(v.Enemies, seen)
	}
	v.GettingUp = list(f.GettingUp(), func(id sim.EnemyID) string { return sim.NewEnemy(id, 0).Name() })
	v.Chains = list(f.Chains(), viewChain)
	v.Placed = placedIn(f)
	v.Search = list(sim.Together(f.Draw), viewDeck)
	for i, card := range f.Hand {
		v.Hand = append(v.Hand, cardOf(f, card, sim.Command{Kind: sim.PlayCard, Index: i}))
	}
	for i, card := range f.Equipped {
		v.Equipped = append(v.Equipped, cardOf(f, card, sim.Command{Kind: sim.Activate, Index: i}))
	}
}

func shelterOf(p sim.Part) Shelter { return Shelter{Percent: p.N, From: p.What} }

func viewChain(c sim.ChainOn) Chain {
	name := func(id sim.CardID) string { return id.Kind().Name }
	return Chain{Done: list(c.Cards[:c.Done], name), Left: list(c.Cards[c.Done:], name), Earns: name(c.Earns)}
}

func fromTheFront(f *sim.Fight) []sim.Enemy {
	return slices.SortedFunc(slices.Values(f.Enemies), func(a, b sim.Enemy) int { return cmp.Compare(a.At, b.At) })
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
	for more, how := range []string{"If you won now,", "If you overexerted to win now,"} {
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
	d := r.Delve
	switch {
	case r.Outcome == sim.Ongoing:
		return ""
	case r.Outcome == sim.Won && d == nil:
		return fmt.Sprintf("You won with %d health left.", r.Health)
	case r.Outcome == sim.Won && d.Level < len(d.Plan().Levels):
		return fmt.Sprintf("You defeated the Keeper on level %d, much earlier than expected! You leave with %d health.", d.Level, r.Health)
	case r.Outcome == sim.Won:
		return fmt.Sprintf("You defeated the Keeper with %d health left.", r.Health)
	case r.Fight.Outcome == sim.Won && r.MaxHealth() <= 0:
		return "You won the fight, but died of exhaustion."
	case d == nil:
		return "You lost the fight."
	case d.Door:
		return fmt.Sprintf("The Keeper defeated you on level %d.", d.Level)
	}
	return fmt.Sprintf("You died on level %d in round %d.", d.Level, d.Round)
}

// cardOf describes a card, and works out what you could do with it right now.
func cardOf(f *sim.Fight, held sim.Card, use sim.Command) Card {
	card := f.Kind(held)
	c := Card{
		ID: held.ID, Num: held.Num, Name: card.Name, Text: card.Text, Face: grownFace(card, held.Growth), Super: card.Super, Cost: f.Cost(held),
		Negative: card.Negative(), Clears: card.ClearedByDiscarding(), Spare: held.Spare(), BonusCard: held.Bonus(), Cheaper: held.Cheaper, Continues: f.Continues(held), Targeted: card.Targeted, Item: card.Item(), Uses: usesOf(held),
		Repeats: f.Repeats(held) && !f.WouldOverexert(held), Overexerts: card.Play != nil && f.WouldOverexert(held),
		Bonus:   f.AttackBonus(held),
		Targets: []Target{}, Absorbs: f.Absorbs(held), Strikes: f.DelayedStrike(card), Ways: []Way{},
	}
	if words := f.Describe(held); len(words) > 0 {
		c.Words, c.Text = words, card.Aloud(words)
	}
	if card.Item() {
		c.equipment(held, use)
	}
	c.previewPlay(f, held, use)
	c.Timely = c.timely(held.Fleeting())
	return c
}

// previewPlay checks the complete command for each choice.
func (c *Card) previewPlay(f *sim.Fight, held sim.Card, use sim.Command) {
	card := f.Kind(held)
	switch {
	case card.Has(sim.Unplayable):
	case card.Choose.Ways() != nil:
		c.Ways = waysOf(f, card.Choose)
		c.Playable = slices.ContainsFunc(c.Ways, func(w Way) bool { return w.Works })
	case c.Targeted:
		c.Targets = targetsOf(f, held, use)
		c.Playable = len(c.Targets) > 0
	default:
		c.Playable = f.Check(use) == nil
		c.Then = f.IfYouDo(use)
		if c.Playable && card.Calls() {
			c.Losses = f.Forecast(held, 0)
		}
	}
}

func waysOf(f *sim.Fight, choices sim.Choices) []Way {
	return list(choices.Ways(), func(w sim.Way) Way {
		way := Way{Way: w, Text: choices.Describe(w), Signs: choices.Signs(w), Works: f.CanChoose(choices, w) == nil}
		if w == sim.Find {
			way.Finds = f.Finds(choices)
		}
		return way
	})
}

// targetsOf is everyone you could aim something at now, and what it would do.
func targetsOf(f *sim.Fight, held sim.Card, use sim.Command) []Target {
	targets := []Target{}
	for _, e := range fromTheFront(f) {
		use.Target = e.At
		if f.Check(use) == nil {
			lost, words, broke := f.PreviewTarget(held, e.At)
			loses := lost[e.At]
			target := aimAt(f, held, use)
			target.Loses, target.Dies, target.Breaks = loses, loses == e.Health, broke
			delete(lost, e.At)
			target.Others, target.Words = lost, words
			target.Super = f.SuperAt(held, e.At)
			targets = append(targets, target)
		}
	}
	for at := range sim.Rank(sim.Ranks) {
		use.Target = at
		if held.Kind().Sets() && !slices.ContainsFunc(targets, func(t Target) bool { return t.At == at }) && f.Check(use) == nil {
			target := aimAt(f, held, use)
			target.Sets = true
			targets = append(targets, target)
		}
	}
	return targets
}

// aimAt is a rank you could aim something at, and what it would mean for you if you did.
func aimAt(f *sim.Fight, held sim.Card, use sim.Command) Target {
	return Target{At: use.Target, Then: f.IfYouDo(use)}
}

func aurasOf(auras []sim.AuraOn) []Aura {
	return list(auras, func(a sim.AuraOn) Aura {
		v := Aura{ID: a.ID, Name: a.Name, Text: a.Explain(), Sign: a.Sign(a.Stacks, sim.Term{}), Stacks: a.Stacks, Left: a.Left, Lasts: a.Lasts(), By: a.By}
		if a.MaxStacks == 1 {
			v.Stacks = 0
		}
		return v
	})
}

func viewDeck(e sim.DeckEntry) DeckCard {
	card, from := e.Kind(), cmp.Or(e.From, "added this fight")
	return DeckCard{ID: e.Card, Lasts: card.Lasts, Name: card.Name, Text: card.Plainly(), Face: grownFace(card, e.Growth), Super: card.Super, Cost: card.Cost, Negative: card.Negative(), Item: card.Item(),
		From: from, Count: e.Count, Cleared: e.Cleared}
}

// usesOf leaves ordinary cards unmarked.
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

func viewAdventurer(a sim.Adventurer) Adventurer {
	return Adventurer{Description: a.Description, ID: a.ID, Name: a.Name, Passive: a.Passive, AbilityName: a.AbilityName, Ability: a.Ability, Signs: linesOf(a.Signs)}
}

// Target previews really use the item or ability, on a copy. There is no
// synthetic card in the hand and no real charge or draw is spent.
func abilityTargets(f *sim.Fight) []Target {
	var all []Target
	for _, e := range fromTheFront(f) {
		c := sim.Command{Kind: sim.UseAbility, Target: e.At}
		if f.Check(c) != nil {
			continue
		}
		g := f.Copy(0)
		g.Draw, g.Discard = nil, nil
		events, err := g.Apply(c)
		if err != nil {
			continue
		}
		lost := f.HealthChanges(g)
		n := lost[e.At]
		delete(lost, e.At)
		broke := slices.ContainsFunc(events, func(event sim.Event) bool { return event.Kind == sim.EnemyBroken && event.Who == e.Subject() })
		all = append(all, Target{At: e.At, Loses: n, Dies: n == e.Health, Breaks: broke, Others: lost, Then: f.After(g)})
	}
	return all
}

// Left is how much exertion you can still use. A card that costs that much or more overexerts you.
func (v View) Left() int { return sim.Bar{Used: v.Exertion, Locked: v.Locked}.Left() }

// Next is your exertion next turn, if you ended your turn now.
func (v View) Next() sim.Bar { return sim.Bar{Used: v.NextBar, Locked: v.NextLocked} }
