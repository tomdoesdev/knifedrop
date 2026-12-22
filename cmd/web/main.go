// Command web serves a simple page for playing the prototype with a mouse.
//
// The page works out no rules of its own. It sends the same lines the headless
// files use, and draws the view it gets back.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"syscall"

	"knifedrop/headless"
	"knifedrop/sim"
)

//go:embed index.html
var page []byte

func main() {
	log.SetFlags(0)
	port := flag.Int("port", 7420, "where to serve the page")
	seed := flag.Uint64("seed", randomSeed(), "replays the same shuffles and enemy plans")
	flag.Parse()

	// Only this computer can reach it.
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", *port))
	if errors.Is(err, syscall.EADDRINUSE) {
		log.Fatalf("Something is already using port %d. If the game is already running, open http://localhost:%d.\n"+
			"Otherwise, use another port: mise run web -- -port %d", *port, *port, *port+1)
	}
	if err != nil {
		log.Fatal(err)
	}
	s := &server{dir: "runs"}
	if err := s.open(*seed); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Open http://localhost:%d to play. Press Ctrl+C to stop.\n", *port)
	log.Fatal(http.Serve(listener, s.handler()))
}

func randomSeed() uint64 { return rand.Uint64N(1_000_000) }

type server struct {
	dir string

	mu      sync.Mutex // guards everything below
	session *headless.Session
	log     []string
}

// open is what you see first: the run you were on, or a new one. Starting a new
// one would replace a save that can't be read, so that waits for you to choose.
func (s *server) open(seed uint64) error {
	first := headless.Choice{Adventurer: sim.Adventurers[0].ID, Weapon: sim.Weapons[0].ID, Offhand: sim.Offhands[0].ID}
	if !headless.CanContinue(s.dir) {
		return s.start(seed, first)
	}
	err := s.use(headless.Continue(s.dir))
	if err != nil {
		log.Printf("Your last run can't be carried on, so this is a practice fight instead: %v", err)
		first.Fight = len(sim.Encounters) + 1
		return s.start(seed, first)
	}
	return nil
}

func (s *server) start(seed uint64, choice headless.Choice) error {
	return s.use(headless.Start(s.dir, seed, choice))
}

// use swaps to another session, if it started properly.
func (s *server) use(session *headless.Session, err error) error {
	if err != nil {
		return err
	}
	if s.session != nil {
		s.session.Close()
	}
	s.session, s.log = session, nil
	s.note(session.Opening)
	return nil
}

// canContinue says whether there's a saved run to go back to, other than the
// one you're in.
func (s *server) canContinue() bool {
	return headless.CanContinue(s.dir) && (!s.session.Saving() || s.session.Crashed != nil)
}

func (s *server) note(events []sim.Event) {
	for _, e := range events {
		s.log = append(s.log, e.String())
	}
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /fight", s.locked(func(*http.Request) (int, error) { return 0, nil }))
	mux.HandleFunc("POST /fight", s.locked(s.newFight))
	mux.HandleFunc("POST /command", s.locked(s.command))
	// Stops other websites from sending commands to the game.
	return http.NewCrossOriginProtection().Handler(mux)
}

// locked runs one request at a time, and answers with the run as it now
// stands, or the reason the request was refused.
func (s *server) locked(do func(*http.Request) (int, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		var answer any
		if status, err := do(r); err != nil {
			w.WriteHeader(status)
			answer = map[string]any{"error": err.Error(), "canContinue": s.canContinue()}
		} else {
			answer = s.view()
		}
		if err := json.NewEncoder(w).Encode(answer); err != nil {
			log.Print(err)
		}
	}
}

// newFight starts the fight that was chosen, or the last one again with the
// same seed, or carries on with the run that was saved.
func (s *server) newFight(r *http.Request) (int, error) {
	var want struct {
		headless.Choice
		Again    bool `json:"again"`
		Continue bool `json:"continue"`
	}
	if err := json.NewDecoder(r.Body).Decode(&want); err != nil {
		return http.StatusBadRequest, err
	}
	switch {
	case want.Continue:
		return http.StatusUnprocessableEntity, s.use(headless.Continue(s.dir))
	case want.Again:
		return http.StatusInternalServerError, s.start(s.session.Seed, s.session.Choice)
	}
	return http.StatusUnprocessableEntity, s.start(randomSeed(), want.Choice)
}

func (s *server) command(r *http.Request) (int, error) {
	var line headless.Line
	if err := json.NewDecoder(r.Body).Decode(&line); err != nil {
		return http.StatusBadRequest, err
	}
	c, err := line.Command(s.session.Run)
	if err != nil {
		return http.StatusUnprocessableEntity, err
	}
	events, err := s.session.Do(c)
	if s.session.Crashed != nil {
		return http.StatusInternalServerError, err
	}
	if events == nil && err != nil {
		return http.StatusUnprocessableEntity, err
	}
	s.note(events)
	if err != nil { // it happened, but saving it went wrong
		s.log = append(s.log, fmt.Sprintf("This might not be saved: %v.", err))
	}
	return 0, nil
}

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
	Blocked   int         `json:"blocked"`
	Winded    bool        `json:"winded"`
	Auras     []auraView  `json:"auras"` // yours
	Enemies   []enemyView `json:"enemies"`
	Hand      []cardView  `json:"hand"`
	Draw      []string    `json:"draw"` // sorted, so it doesn't give away the order
	Discard   []string    `json:"discard"`
	Graveyard []string    `json:"graveyard"`
	Log       []string    `json:"log"`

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

	Fight       int            `json:"fight"` // which one you're on, from 1
	FightCount  int            `json:"fightCount"`
	Between     bool           `json:"between"`
	Camp        []campChoice   `json:"camp"` // what you can do between fights
	Fatigue     int            `json:"fatigue"`
	Exhausted   bool           `json:"exhausted"` // the next fight's Fatigue could kill you
	NextLevel   int            `json:"nextLevel"` // of attention
	Ambush      int            `json:"ambush"`    // extra enemies waiting in the next fight
	Adventurer  sim.Adventurer `json:"adventurer"`
	CanAbility  bool           `json:"canAbility"`
	Nimble      bool           `json:"nimble"` // the next item goes straight to your hand
	Adventurers []option       `json:"adventurers"`
	CanContinue bool           `json:"canContinue"` // there's a saved run to go back to

	Choice   headless.Choice `json:"choice"` // what this run was started with
	Fights   []option        `json:"fights"` // and what else you could choose
	Weapons  []option        `json:"weapons"`
	Offhands []option        `json:"offhands"`
}

// campChoice is a button, and the line it sends.
type campChoice struct {
	Name string        `json:"name"`
	Note string        `json:"note"`
	Line headless.Line `json:"line"`
}

type option struct {
	ID   any    `json:"id"`
	Name string `json:"name"`
}

type enemyView struct {
	At        sim.Square `json:"at"`
	Name      string     `json:"name"`
	Health    int        `json:"health"`
	MaxHealth int        `json:"maxHealth"`
	Plan      string     `json:"plan"`
	Auras     []auraView `json:"auras"`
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
	Negative   bool         `json:"negative"`
	Targeted   bool         `json:"targeted"`
	Playable   bool         `json:"playable"`
	Overexerts bool         `json:"overexerts"` // even with nobody in the way
	Bonus      int          `json:"bonus"`      // extra damage it would do now
	Targets    []targetView `json:"targets"`    // the enemies it can be aimed at now
	Item       bool         `json:"item"`       // uses your quick action instead of exertion
	Slots      []sim.Slot   `json:"slots"`      // the gear it can be applied to now
}

type itemView struct {
	ID     sim.CardID `json:"id"`
	Name   string     `json:"name"`
	Text   string     `json:"text"`
	Noise  int        `json:"noise"`
	Weight int        `json:"weight"`
}

type targetView struct {
	At         sim.Square `json:"at"`
	Cost       int        `json:"cost"` // including reach
	Overexerts bool       `json:"overexerts"`
	Loses      int        `json:"loses"` // health
	Dies       bool       `json:"dies"`
}

func (s *server) view() view {
	r := s.session.Run
	f := r.Fight
	v := view{
		Fight: r.Number, FightCount: r.Fights(), Between: r.Between(), Camp: s.camp(),
		CanContinue: s.canContinue(),
		Over:        f.Outcome != sim.Ongoing || r.Outcome != sim.Ongoing || s.session.Crashed != nil, Ending: ending(r), Won: r.Outcome == sim.Won,
		Fatigue: r.Fatigue, Exhausted: r.CouldDieOfFatigue(), NextLevel: r.NextLevel(),
		Adventurer: f.Adventurer.Adventurer(), CanAbility: f.Check(sim.Command{Kind: sim.UseAbility}) == nil, Nimble: f.Nimble(),
		Seed: s.session.Seed, File: s.session.File, Round: f.Round,
		Health: r.Health, MaxHealth: r.MaxHealth(), Block: f.Block,
		Exertion: f.Exertion, BarSize: sim.BarSize, Blocked: f.Blocked,
		Winded: f.Winded, Auras: auraViews(r.Auras()),
		Enemies: []enemyView{}, Hand: []cardView{},
		Draw: names(f.Draw), Discard: names(f.Discard), Graveyard: names(f.Graveyard),
		Log:       append([]string{}, s.log...),
		Attention: r.Attention, Quick: !f.QuickUsed,
		CanRummage: f.Check(sim.Command{Kind: sim.Rummage}) == nil, RummageNoise: f.RummageNoise(),
		Weight: r.Weight(), Load: sim.ComfortableLoad,
		Satchel: itemViews(f.Satchel), Bag: len(f.Bag), Belt: []cardView{}, Baggage: itemViews(f.Baggage),
		Applied: map[sim.Slot]string{},
	}
	v.Choice = s.session.Choice
	v.Fights = []option{{0, "Whole run: all five"}}
	for i, e := range sim.Encounters {
		v.Fights = append(v.Fights, option{i + 1, describe(e)})
	}
	v.Fights = append(v.Fights, option{len(sim.Encounters) + 1, describe(sim.Practice)})
	for _, a := range sim.Adventurers {
		v.Adventurers = append(v.Adventurers, option{a.ID, a.Name})
	}
	for _, g := range sim.Weapons {
		v.Weapons = append(v.Weapons, option{g.ID, g.Name})
	}
	for _, g := range sim.Offhands {
		v.Offhands = append(v.Offhands, option{g.ID, g.Name})
	}
	for _, e := range f.Enemies {
		v.Enemies = append(v.Enemies, enemyView{
			At: e.At, Name: e.Name(), Health: e.Health, MaxHealth: e.MaxHealth(),
			Plan: f.Plan(e), Auras: auraViews(f.Auras(e.Subject())),
		})
	}
	if r.Between() { // show what you've packed, not how the last fight ended
		v.Block = 0
		v.Satchel, v.Bag = itemViews(r.Pack), 0
		v.Draw, v.Discard, v.Graveyard = []string{}, []string{}, []string{}
		v.Blocked = min(sim.PipsFor(r.Weight()), sim.MaxBlocked)
		v.Exertion, v.Winded = v.Blocked, false
	}
	if r.Number < r.Fights() {
		v.Ambush = r.NextAmbush()
	}
	for i, card := range f.Hand {
		if v.Between {
			break
		}
		v.Hand = append(v.Hand, s.card(card, sim.Command{Kind: sim.PlayCard, Index: i}))
	}
	for i, card := range r.Belt {
		v.Belt = append(v.Belt, s.card(card, sim.Command{Kind: sim.UseBelt, Index: i}))
	}
	for slot, id := range f.Applied {
		if v.Between {
			break
		}
		v.Applied[slot] = id.Kind().Name
	}
	return v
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
	rest := fmt.Sprintf("Resting adds %d attention", sim.RestNoise)
	if r.Rested {
		rest = "You're already resting, so it's silent"
	}
	for _, c := range r.Legal() {
		choice := campChoice{Line: headless.Record(r.Fight, c)}
		switch c.Kind {
		case sim.EatToHeal:
			choice.Name = fmt.Sprintf("Eat a ration to heal %d", min(sim.RationHealing, r.MaxHealth()-r.Health))
			choice.Note = rest
		case sim.EatForFatigue:
			choice.Name = "Eat a ration to clear 1 Fatigue"
			choice.Note = rest
		case sim.TakeIdol:
			weight := sim.Idol.Kind().Weight
			choice.Name = "Take the golden idol"
			choice.Note = fmt.Sprintf("Weighs %d, so %d of your exertion bar would be blocked. Get it out for a better win",
				weight, min(sim.PipsFor(r.Weight()+weight), sim.MaxBlocked))
		case sim.NextFight:
			choice.Name = fmt.Sprintf("Go on to fight %d of %d", r.Number+1, r.Fights())
			choice.Note = fmt.Sprintf("Adds %d attention", sim.FightNoise)
			if r.IdolHere {
				choice.Note += ". The idol stays here"
			}
		}
		choices = append(choices, choice)
	}
	return choices
}

// ending says how the run went, or nothing if it isn't over.
func ending(r *sim.Run) string {
	switch {
	case r.Outcome == sim.Ongoing:
		return ""
	case r.Outcome == sim.Won && r.Fights() == 1:
		return fmt.Sprintf("You won with %d health left.", r.Health)
	case r.Outcome == sim.Won && r.HasIdol():
		return fmt.Sprintf("You got out with the golden idol, and %d health left. A great run!", r.Health)
	case r.Outcome == sim.Won:
		return fmt.Sprintf("You got out alive with %d health left. Next time, get the idol out too.", r.Health)
	case r.Attention >= sim.HuntAt:
		return "The whole dungeon heard you, and the Keeper came."
	case r.Fight.Outcome == sim.Won:
		return "You won the fight, but died of exhaustion."
	}
	return fmt.Sprintf("You died in fight %d of %d.", r.Number, r.Fights())
}

// card describes a card, and works out what you could do with it right now.
func (s *server) card(held sim.Card, use sim.Command) cardView {
	f, card := s.session.Run.Fight, held.Kind()
	c := cardView{
		ID: held.ID, Name: card.Name, Text: card.Text, Cost: card.Cost,
		Negative: card.Negative(), Targeted: card.Targeted, Item: card.Item(),
		Overexerts: card.Play != nil && f.WouldOverexert(held, sim.Square{}),
		Bonus:      f.AttackBonus(held),
		Targets:    []targetView{}, Slots: []sim.Slot{},
	}
	switch {
	case card.Targeted:
		for _, e := range f.Enemies {
			use.Target = e.At
			if f.Check(use) == nil {
				loses := f.Forecast(held, e.At)[e.At]
				c.Targets = append(c.Targets, targetView{e.At, f.Cost(held, e.At), f.WouldOverexert(held, e.At), loses, loses == e.Health})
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
	views := []auraView{}
	for _, a := range auras {
		v := auraView{Name: a.Name, Text: a.Text, Stacks: a.Stacks, Left: a.Left}
		if a.MaxStacks == 1 {
			v.Stacks = 0
		}
		views = append(views, v)
	}
	return views
}

func itemViews(pile []sim.Card) []itemView {
	views := []itemView{}
	for _, item := range pile {
		card := item.Kind()
		views = append(views, itemView{item.ID, card.Name, card.Text, card.Noise, card.Weight})
	}
	return views
}

func names(pile []sim.Card) []string {
	ns := []string{}
	for _, card := range pile {
		ns = append(ns, card.Kind().Name)
	}
	slices.Sort(ns)
	return ns
}
