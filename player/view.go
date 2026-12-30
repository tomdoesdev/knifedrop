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
	Loses      int         `json:"loses"`             // health, if you ended your turn now
	Dies       bool        `json:"dies"`              // if you ended your turn now
	Unknown    bool        `json:"unknown,omitempty"` // nobody can say what ending your turn would do, because it depends on your next roll, or a rule is broken
	Dodges     sim.Dodging `json:"dodges"`            // if you ended your turn now. All 0 if you wouldn't dodge anything
	Footing    sim.Footing `json:"footing"`
	Block      int         `json:"block"`     // all of it
	KeptBlock  int         `json:"keptBlock"` // how much of that is permanent
	Exertion   int         `json:"exertion"`
	BarSize    int         `json:"barSize"`
	Locked     int         `json:"locked"`     // how many of its pips you can't use for the rest of the fight, from overexerting
	Locks      int         `json:"locks"`      // how many more overexerting would lock, if it kills nobody
	NextBar    int         `json:"nextBar"`    // where the bar would be next turn if you stopped now
	CostsATurn bool        `json:"costsATurn"` // overexerting would lose you your next turn, if it kills nobody
	Winded     bool        `json:"winded"`
	Auras      []Aura      `json:"auras"`          // yours
	Dice       *Dice       `json:"dice,omitempty"` // nothing, if you use exertion
	Chains     []Chain     `json:"chains"`         // the ones you've started this turn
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
	CanRedraw  bool        `json:"canRedraw"` // you haven't yet this fight, so you can swap cards in your hand for others
	Draw       []string    `json:"draw"`      // sorted, so it doesn't give away the order
	Discard    []string    `json:"discard"`
	Graveyard  []string    `json:"graveyard"`

	Log Log `json:"log"` // what's happened so far

	Threat      int  `json:"threat"`
	UsedItem    bool `json:"usedItem"` // this turn
	UsedAbility bool `json:"usedAbility"`

	OwnDice  []sim.DieNet `json:"ownDice"` // for the whole run
	Slots    int          `json:"slots"`   // for equipment you start each fight with. In a fight, you can have more on
	Equipped []Card       `json:"equipped"`
	Pack     []Card       `json:"pack"`     // the rest of your equipment, between fights. It's playable if you could put it in a slot now
	CanMerge bool         `json:"canMerge"` // you have enough spares for a star
	Deck     []DeckCard   `json:"deck"`     // what it's made of, and never the order

	Row            *Row       `json:"row"` // nothing, if it's only a fight that was set up by hand
	Between        bool       `json:"between"`
	Choices        []Choice   `json:"-"`         // what you can do between fights
	Strains        int        `json:"strains"`   // in your deck, for this fight
	Toughness      int        `json:"toughness"` // your maximum health, before any auras lower it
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

// Dice is everything you have to pay with, and what you could do about it.
type Dice struct {
	Now       []Die                 `json:"now"`              // the ones you haven't used
	Kept      []Die                 `json:"kept"`             // set aside for next turn
	Next      int                   `json:"next"`             // how many you'd have next turn
	Coming    []sim.DieNet          `json:"coming,omitempty"` // the ones you'd roll then
	CanBorrow bool                  `json:"canBorrow"`
	Lendables []sim.Lendable        `json:"lendables,omitempty"` // which one you could borrow, if they aren't all the same
	Notes     []sim.EnchantmentNote `json:"notes,omitempty"`     // what the enchantments on your dice do
	Bends     []sim.Bend            `json:"bends"`               // what your ability could do to them now
	Enchants  *sim.Enchanting       `json:"enchants,omitempty"`  // what your ability would put on a die you choose
}

type Die struct {
	Num  int `json:"num"`
	Like int `json:"like"` // the first of your dice that's the same as this one
	sim.Face
	Names []string   `json:"names,omitempty"` // of the enchantments that are working
	Net   sim.DieNet `json:"net"`
}

// Show is what some of them have to offer, in the order you chose them.
func (d *Dice) Show(nums []int) []sim.Face {
	var shows []sim.Face
	for _, num := range nums {
		if i := slices.IndexFunc(d.Now, func(each Die) bool { return each.Num == num }); i >= 0 {
			shows = append(shows, d.Now[i].Face)
		}
	}
	return shows
}

func (d *Dice) likes(num int) int {
	if i := slices.IndexFunc(d.Now, func(each Die) bool { return each.Num == num }); i >= 0 {
		return d.Now[i].Like
	}
	return num
}

// Alike is whether some dice you've chosen are the same as others, in the same order.
func (d *Dice) Alike(a, b []int) bool {
	return slices.EqualFunc(a, b, func(x, y int) bool { return d.likes(x) == d.likes(y) })
}

func viewDice(f *sim.Fight, dice []sim.Die) []Die {
	return list(dice, func(d sim.Die) Die { return Die{d.Num, f.FirstLike(d), d.Face(), d.Names(f.Catalog), f.Net(d)} })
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
	Passive bool        `json:"passive,omitempty"`
	ID      sim.AuraID  `json:"id"`
	Name    string      `json:"name"`
	Text    string      `json:"text"`
	Sign    sim.Sign    `json:"sign"`
	Stacks  int         `json:"stacks"` // 0 if it never stacks
	Left    int         `json:"left"`   // turns, or 0 for the rest of the fight
	Lasts   string      `json:"lasts"`  // how long it's for, in words, or nothing if it's for the rest of the fight
	By      sim.Subject `json:"by"`     // the enemy who gave it, or 0 if it wasn't one
}

// Chain is one you've started. Finish it before your turn ends to earn a card.
type Chain struct {
	Done  []string `json:"done"`
	Left  []string `json:"left"`
	Earns string   `json:"earns"`
}

type Card struct {
	pending *aims
	ID      sim.CardID `json:"id"`
	Num     int        `json:"num"` // physical copy
	Name    string     `json:"name"`
	Text    string     `json:"text"`
	Face
	Super        string           `json:"super"` // what else it does in the ranks it's super effective in, or nothing
	Cost         int              `json:"cost"`
	Dice         sim.DiceCost     `json:"dice,omitzero"`  // what it costs if you roll dice
	Pays         []sim.DieRef     `json:"pays,omitempty"` // what the lowest dice that would pay for it show, if you don't aim it
	CostVaries   bool             `json:"costVaries"`     // it depends on who you aim it at, so Cost is the least it could be
	Negative     bool             `json:"negative"`
	Clears       bool             `json:"clears"`    // by discarding others
	Spare        bool             `json:"spare"`     // you can discard it, to clear another
	BonusCard    bool             `json:"bonusCard"` // it doesn't count towards how many you can hold
	Cheaper      int              `json:"cheaper"`   // how much less it costs than usual, which Cost already counts
	Continues    bool             `json:"continues"` // a chain you've started
	Ready        bool             `json:"ready"`     // you have what it asks for, so it would do more
	Timely       bool             `json:"timely"`    // now's the moment for it. timely.go says when that is
	Targeted     bool             `json:"targeted"`
	Playable     bool             `json:"playable"`
	RepeatSource string           `json:"repeat_source"` // doubled by an effect
	Overexerts   bool             `json:"overexerts"`
	Bonus        int              `json:"bonus"`            // extra damage it would do now
	Losses       map[sim.Rank]int `json:"losses,omitempty"` // all ranks affected by an unaimed attack
	Targets      []Target         `json:"targets"`          // the enemies it can be aimed at now, from the front, and then any empty ranks
	Item         bool             `json:"item"`
	Quick        bool             `json:"quick"`
	Grant        *DeckCard        `json:"grant,omitempty"`
	Uses         int              `json:"uses"`               // charges remaining on this copy
	Copies       *Copies          `json:"copies,omitempty"`   // if it's equipment, between fights
	Absorbs      int              `json:"absorbs"`            // how much breath you'd get back for taking it in yourself, or 0 if you can't
	Strikes      bool             `json:"strikes"`            // it lands on a rank next turn, whoever's there
	Ways         []Way            `json:"ways"`               // what you can choose to do with it
	Enchants     *sim.Enchanting  `json:"enchants,omitempty"` // what it would put on a die you choose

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
	Super    string       `json:"super"`
	Cost     int          `json:"cost"`
	Dice     sim.DiceCost `json:"dice,omitzero"` // what it costs if you roll dice
	Negative bool         `json:"negative"`
	Item     bool         `json:"item"`
	Lasts    bool         `json:"lasts"` // from fight to fight, until you use it up or rest it off
	From     string       `json:"from"`
	Numbers  []int        `json:"numbers,omitempty"` // copies in the draw pile, sorted independently of draw order
	Count    int          `json:"count"`
	Cleared  int          `json:"cleared"`
	Copies   *Copies      `json:"copies,omitempty"` // if it's equipment you could take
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

// display resolves IDs using the current game's content. Its methods can
// render whole lists without keeping a live catalog in the view.
type display struct{ *sim.Catalog }

// grownFace is the face of one copy, with its stars and its memory fragment.
func (d display) grownFace(k sim.CardKind, g sim.Growth) Face {
	c := d.faceOf(k)
	c.Stars = min(g.Stars(), k.MostStars())
	if g.Fragment != "" {
		f := d.fragmentOf(g.Fragment)
		c.Fragment = &f
		c.Notes = append(c.Notes, sim.Note{Name: f.Name, Sign: sim.Sign{Means: sim.SignStarting}, Text: f.Text})
	}
	return c
}

func (d display) faceOf(k sim.CardKind) Face {
	notes := append(k.KeywordNotes(), d.Notes(k.Signs)...)
	if k.Item() && k.Gear.Grants != "" {
		grant := k.Gear.Grants.Kind(d.Catalog)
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
	Critical sim.Description  `json:"critical,omitempty"`
	Others   map[sim.Rank]int `json:"others,omitempty"` // collateral damage, by original rank
	Words    sim.Description  `json:"words,omitempty"`  // direct hits against this specific enemy
	At       sim.Rank         `json:"at"`
	Loses    int              `json:"loses"` // health
	Dies     bool             `json:"dies"`
	Breaks   bool             `json:"breaks"`         // what it's doing
	Cost     int              `json:"cost"`           // of the card, because it can depend on who you aim it at
	Pays     []sim.DieRef     `json:"pays,omitempty"` // what the lowest dice that would pay for it show
	Dice     sim.DiceCost     `json:"dice,omitzero"`  // the same, if you roll dice
	Over     bool             `json:"over"`           // that would overexert you
	Super    bool             `json:"super"`          // it's in range, so it gets something extra
	Sets     bool             `json:"sets"`           // there's nobody there, so it waits for someone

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
	Signs       []sim.Signs      `json:"signs"`          // what the ability does
	Dice        int              `json:"dice,omitempty"` // how many they roll each turn, or 0 if they use exertion

	targeted bool // you aim the ability
}

// Look and Frame are the same as a Guard's, for anywhere that a broken rule should panic.
func Look(r *sim.Run) View  { return (*Guard)(nil).Look(r) }
func Frame(r *sim.Run) View { return (*Guard)(nil).Frame(r) }

func project(r *sim.Run, g *Guard, lazy bool) View {
	f := r.Fight
	v := View{
		Between: r.Delve != nil && f.Outcome == sim.Won, Choices: choices(r), Row: rowOf(r), // even once you've left
		Over:   f.Outcome != sim.Ongoing || r.Outcome != sim.Ongoing,
		Ending: ending(r), Won: r.Outcome == sim.Won,

		Adventurer: viewAdventurer(r.Who()), Health: r.Health, MaxHealth: r.MaxHealth(),
		Toughness: r.Toughness, Threat: r.Threat,
		Auras: aurasOf(r.Auras()), Deck: list(r.Deck(), display{r.Catalog}.viewDeck),

		Ranks: sim.Ranks, FrontRanks: sim.FrontRanks, BackRanks: sim.BackRanks, BarSize: sim.BarSize, Slots: r.Slots, OwnDice: ownDice(r),
		Chains: []Chain{}, Enemies: []Enemy{}, Coming: []int{}, Waiting: []string{}, GettingUp: []string{}, Placed: []Placed{}, Hand: []Card{}, Equipped: []Card{},
	}
	v.Memories = r.Memories
	v.showClasses(r)
	if v.Between { // how the last fight ended doesn't matter now
		v.showLoadout(r)
		v.Draw, v.Discard, v.Graveyard = []string{}, []string{}, []string{}
	} else {
		v.showFight(f, g, lazy)
	}
	return v
}

func (v *View) showFight(f *sim.Fight, g *Guard, lazy bool) {
	d := display{f.Catalog}
	enemies := fromTheFront(f)
	v.Round, v.UsedItem, v.UsedAbility = f.Round, f.UsedItem, f.UsedAbility
	g.Try(func() { v.CanAbility = f.Check(f.Suggest(sim.Command{Kind: sim.UseAbility})) == nil })
	v.AbilityLeft = f.AbilityLeft()
	if f.RollsDice() {
		v.Dice = &Dice{Now: viewDice(f, f.Dice), Kept: viewDice(f, f.Kept), Next: f.NextDice(), Coming: f.ComingDice(), CanBorrow: f.CanBorrow(), Lendables: f.Lendables(), Notes: f.Notes(), Bends: []sim.Bend{}}
		g.Try(func() { v.Dice.Enchants = f.Enchants(sim.Command{Kind: sim.UseAbility}) })
		g.Try(func() { v.Dice.Bends = append(v.Dice.Bends, f.Bends()...) })
		v.CanAbility = v.CanAbility || len(v.Dice.Bends) > 0
	}
	if v.Adventurer.targeted {
		v.AbilityTargets = targetsOf(f, g, sim.Command{Kind: sim.UseAbility}, enemies, nil)
		v.CanAbility = len(v.AbilityTargets) > 0
	}
	v.CanRedraw = f.CanRedraw()
	v.Strains, v.Locked, v.KeptBlock = f.Strains(), f.Locked, f.KeptBlock
	g.Try(func() { v.Locks, v.CostsATurn, v.Footing = f.Locks(), f.CostsATurn(), f.Footing() })
	turn := sim.TurnPreview{Coming: []int{}, NextBar: f.Exertion}
	v.Unknown = g.Try(func() { turn = f.PreviewTurn() }) || turn.Uncertain
	v.Block, v.Exertion, v.NextBar, v.Winded = f.Guard(), f.Exertion, turn.NextBar, f.Winded
	v.Loses, v.Dies, v.Dodges, v.Coming = turn.Loses, turn.Dies, turn.Dodges, turn.Coming
	v.Log = logOf(f.Log())
	v.Draw, v.Discard, v.Graveyard = d.names(f.Draw), d.names(f.Discard), d.names(f.Graveyard)
	for _, e := range enemies {
		if e.At.Waiting() {
			v.Waiting = append(v.Waiting, e.Name())
			continue
		}
		seen := stranger(e)
		g.Try(func() { seen = d.enemyOf(f, e) })
		v.Enemies = append(v.Enemies, seen)
	}
	v.GettingUp = list(f.GettingUp(), func(id sim.EnemyID) string { return id.Name(f.Catalog) })
	v.Chains = list(f.Chains(), d.viewChain)
	g.Try(func() { v.Placed = placedIn(f) })
	v.Search = list(sim.Together(f.Draw), d.viewDeck)
	v.showHand(handView{fight: f, guard: g, enemies: enemies}, lazy)
}

func (d display) enemyOf(f *sim.Fight, e sim.Enemy) Enemy {
	seen := Enemy{
		At: e.At, ID: e.ID, Name: e.Name(), Health: e.Health, MaxHealth: e.MaxHealth(),
		Num: e.Subject(), Plan: f.Plan(e), Signs: linesOf(f.PlanSigns(e)), Lands: f.Lands(e), Hits: f.Attack(e), Breaks: f.ToBreak(e), FromBack: e.FromBack(), Delays: e.Delays(), Leaves: e.Leaves(), Shelter: shelterOf(f.Shelter(e)), Guards: f.WillGuard(e), Auras: aurasOf(f.Auras(e.Subject())),
	}
	seen.About, seen.Notes = about(seen), d.Notes(seen.Signs)
	return seen
}

// All cards share the same target order and, for deferred inspections,
// a single frozen view of the fight.
type handView struct {
	fight, snapshot *sim.Fight
	guard           *Guard
	enemies         []sim.Enemy
}

func (v *View) showHand(h handView, lazy bool) {
	f := h.fight
	// A flat-footed player needs the result of every target to decide
	// which cards to highlight. Otherwise one safe play settles both badges.
	if lazy && len(v.Enemies) > 1 && !v.Footing.Flat {
		h.snapshot = f.Visible()
	}
	for _, card := range f.Hand {
		v.Hand = append(v.Hand, h.cardOf(card, sim.Command{Kind: sim.PlayCard, Num: card.Num}))
	}
	h.snapshot = nil // equipped items expose all targets immediately
	for _, card := range f.Equipped {
		v.Equipped = append(v.Equipped, h.cardOf(card, sim.Command{Kind: sim.Activate, Num: card.Num}))
	}
}

func shelterOf(p sim.Part) Shelter { return Shelter{Percent: p.N, From: p.What} }

func (d display) viewChain(c sim.ChainOn) Chain {
	name := func(id sim.CardID) string { return id.Kind(d.Catalog).Name }
	return Chain{Done: list(c.Cards[:c.Done], name), Left: list(c.Cards[c.Done:], name), Earns: name(c.Earns)}
}

// Began is who you met at the start of this fight, without what they plan. Some might have died before your first turn.
func Began(r *sim.Run) []Enemy {
	return list(r.Fight.Began(), stranger)
}

func stranger(e sim.Enemy) Enemy {
	return Enemy{
		At: e.At, ID: e.ID, Name: e.Name(), Health: e.Health, MaxHealth: e.MaxHealth(), Num: e.Subject(),
		Plan: "Nobody can tell what it will do", Signs: []sim.Signs{}, Notes: []sim.Note{}, About: []string{}, Auras: []Aura{},
	}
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
	case d == nil:
		return "You lost the fight."
	case d.Door:
		return fmt.Sprintf("The Keeper defeated you on level %d.", d.Level)
	case d.Stacks != nil:
		return fmt.Sprintf("You died on level %d after %d of %d victories.", d.Level, d.Stacks.Wins, d.Stacks.Goal)
	}
	return fmt.Sprintf("You died on level %d in round %d.", d.Level, d.Round)
}

// cardOf describes a card, and works out what you could do with it right now. If a rule about
// it is broken, you see it as it's printed.
func (h handView) cardOf(held sim.Card, use sim.Command) Card {
	var c Card
	card := h.fight.Kind(held)
	if h.guard.Try(func() { c = h.described(held, card, use) }) {
		c = display{h.fight.Catalog}.printed(held)
	}
	h.guard.Try(func() { c.previewPlay(h, card, use) })
	h.guard.Try(func() { c.Enchants = h.fight.Enchants(use) })
	c.Timely = c.timely(held.Fleeting(h.fight.Catalog))
	return c
}

// printed leaves out everything that depends on the fight.
func (d display) printed(held sim.Card) Card {
	k := held.Kind(d.Catalog)
	return Card{
		ID: held.ID, Num: held.Num, Name: k.Name, Text: k.Text, Face: d.grownFace(k, held.Growth), Super: k.Super, Cost: held.UsualCost(d.Catalog, held.ID), Dice: k.DiceCost(),
		Negative: k.Negative(), Targeted: k.Targeted, Item: k.Item(), Targets: []Target{}, Ways: []Way{},
	}
}

func (h handView) described(held sim.Card, card sim.CardKind, use sim.Command) Card {
	f := h.fight
	if len(use.Dice) > 0 && use.Kind == sim.PlayCard {
		f = f.PayingWith(held.Num, use.Dice)
	}
	d := display{f.Catalog}
	c := Card{
		ID: held.ID, Num: held.Num, Name: card.Name, Text: card.Text, Face: d.grownFace(card, held.Growth), Super: card.Super, Cost: f.Cost(held), CostVaries: f.CostVaries(held), Dice: f.DiceCost(held),
		Negative: card.Negative(), Clears: card.ClearedByDiscarding(), Spare: held.Spare(f.Catalog), BonusCard: held.Bonus(f.Catalog), Cheaper: held.Cheaper, Continues: f.Continues(held), Ready: f.Ready(held), Targeted: card.Targeted, Item: card.Item(),
		RepeatSource: f.RepeatSource(held), Overexerts: card.Play != nil && f.WouldOverexert(held),
		Bonus:   f.AttackBonus(held),
		Targets: []Target{}, Absorbs: f.Absorbs(held), Strikes: f.DelayedStrike(card), Ways: []Way{},
	}
	c.Critical = f.DescribeCritical(held)
	if words := f.Describe(held); len(words) > 0 {
		c.Words, c.Text = words, card.Aloud(words)
	}
	if card.Item() {
		c.Uses = held.UsesLeft(f.Catalog)
		c.equipment(d, card.Gear, use)
	}
	return c
}

// previewPlay checks the complete command for each choice.
func (c *Card) previewPlay(h handView, card sim.CardKind, use sim.Command) {
	f := h.fight
	switch {
	case card.Has(sim.Unplayable):
	case card.Choose.Ways() != nil:
		c.Ways = waysOf(f, card.Choose)
		c.Playable = slices.ContainsFunc(c.Ways, func(w Way) bool { return w.Works }) && f.Affords(sim.CardByNumber(f.Hand, use.Num))
	case c.Targeted:
		c.aimAt(h, use, card.Sets())
		c.Playable = len(c.Targets) > 0
	default:
		use = f.Suggest(use)
		c.Pays = showing(f, use.Dice)
		p, err := h.guard.predict(f, use)
		c.Playable, c.Then = err == nil, p.Then
		if !card.Targeted && len(p.Words) > 0 && card.HasLiveText() {
			c.Words, c.Text = p.Words, card.Aloud(p.Words)
		}
		if card.Calls() {
			c.Losses = p.Losses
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

// Placement also targets empty spaces. It needs the entire set of
// occupied ranks before it can offer those choices in display order.
func (c *Card) aimAt(h handView, use sim.Command, sets bool) {
	if h.snapshot != nil && !sets {
		c.pending = &aims{fight: h.snapshot, guard: h.guard, use: use}
	}
	c.Targets = targetsOf(h.fight, h.guard, use, h.enemies, c.pending)
	if sets {
		c.addPlacements(h, use)
	}
}

type aims struct {
	fight *sim.Fight
	guard *Guard
	use   sim.Command
	rest  []sim.Enemy
}

// Inspect fills the remaining targets once, in the same order as Look.
func (c *Card) Inspect() *Card {
	if a := c.pending; a != nil {
		c.Targets = append(c.Targets, targetsOf(a.fight, a.guard, a.use, a.rest, nil)...)
		c.pending = nil
	}
	return c
}

// Cards, equipment and abilities all use one prediction per legal target.
func targetsOf(f *sim.Fight, g *Guard, use sim.Command, enemies []sim.Enemy, pending *aims) []Target {
	targets := []Target{}
	for i, e := range enemies {
		use.Target = e.At
		use := f.Suggest(use)
		p, err := g.predict(f, use)
		if err != nil {
			continue
		}
		lost := p.Losses[e.At]
		delete(p.Losses, e.At)
		target := Target{
			At: e.At, Pays: showing(f, use.Dice), Loses: lost, Dies: lost == e.Health, Others: p.Losses,
			Words: p.Words, Critical: p.Critical, Breaks: p.Breaks, Then: p.Then,
		}
		target.priced(f, use)
		targets = append(targets, target)
		if pending != nil && !p.Then.Dies {
			pending.rest = enemies[i+1:]
			break
		}
	}
	return targets
}

// showing is what the dice for a command show, from the lowest.
func showing(f *sim.Fight, nums []int) []sim.DieRef {
	var some []int
	for _, d := range f.Dice {
		if slices.Contains(nums, d.Num) {
			some = append(some, d.Num)
		}
	}
	refs := f.NameDice(some)
	slices.SortStableFunc(refs, func(a, b sim.DieRef) int { return a.Shows - b.Shows })
	return refs
}

// Only a card has a price. What you use from your equipment is always free.
func (t *Target) priced(f *sim.Fight, use sim.Command) {
	if use.Kind != sim.PlayCard {
		return
	}
	card := sim.CardByNumber(f.Hand, use.Num)
	t.Dice = f.DiceCostAt(card, t.At)
	t.Super, t.Cost, t.Over = f.SuperAt(card, t.At), f.CostAt(card, t.At), f.WouldOverexertAt(card, t.At)
}

// Aimed is what the card looks like once you've chosen someone, or the card as it was if you haven't.
func (c Card) Aimed(t *Target) Card {
	if t != nil && c.CostVaries {
		c.Cost, c.Dice, c.Overexerts, c.CostVaries = t.Cost, t.Dice, t.Over, false
	}
	return c
}

// Empty ranks come after occupied targets in both clients.
func (c *Card) addPlacements(h handView, use sim.Command) {
	for at := range sim.Rank(sim.Ranks) {
		if slices.ContainsFunc(c.Targets, func(t Target) bool { return t.At == at }) {
			continue
		}
		use.Target = at
		use := h.fight.Suggest(use)
		if p, err := h.guard.predict(h.fight, use); err == nil {
			empty := Target{At: at, Pays: showing(h.fight, use.Dice), Then: p.Then, Sets: true}
			empty.priced(h.fight, use)
			c.Targets = append(c.Targets, empty)
		}
	}
}

// Filter at the player boundary. Combat and trials still need the full
// set of statuses on both sides, including hidden stacks and durations.
func aurasOf(auras []sim.AuraOn) []Aura {
	visible := make([]Aura, 0, len(auras))
	for _, a := range auras {
		if a.Hidden {
			continue
		}
		v := Aura{Passive: a.Passive, ID: a.ID, Name: a.Name, Text: a.Explain(), Sign: a.Sign(a.Stacks, sim.Term{}), Stacks: a.Stacks, Left: a.Left, Lasts: a.Lasts(), By: a.By}
		if a.MaxStacks == 1 {
			v.Stacks = 0
		}
		visible = append(visible, v)
	}
	return visible
}

func (d display) viewDeck(e sim.DeckEntry) DeckCard {
	card, from := e.Kind(d.Catalog), cmp.Or(e.From, "added this fight")
	return DeckCard{ID: e.Card, Lasts: card.Lasts, Name: card.Name, Text: card.Plainly(), Face: d.grownFace(card, e.Growth), Super: card.Super, Cost: e.UsualCost(d.Catalog, e.Card), Dice: withCharge(card.DiceCost(), e.Charge), Negative: card.Negative(), Item: card.Item(),
		From: from, Numbers: e.Numbers, Count: e.Count, Cleared: e.Cleared}
}

func withCharge(c sim.DiceCost, held int) sim.DiceCost {
	c.Held = held
	return c
}

func (d display) names(pile []sim.Card) []string {
	ns := list(pile, func(card sim.Card) string { return card.Name(d.Catalog) })
	slices.Sort(ns)
	return ns
}

func viewAdventurer(a sim.Adventurer) Adventurer {
	return Adventurer{Description: a.Description, ID: a.ID, Name: a.Name, Passive: a.Passive, AbilityName: a.AbilityName, Ability: a.Ability, Signs: linesOf(a.Signs), Dice: a.Dice, targeted: a.Active.Targeted}
}

// Left is how much exertion you can still use. A card that costs that much or more overexerts you.
func (v View) Left() int { return sim.Bar{Used: v.Exertion, Locked: v.Locked}.Left() }

// Next is your exertion next turn, if you ended your turn now.
func (v View) Next() sim.Bar { return sim.Bar{Used: v.NextBar, Locked: v.Locked} }
