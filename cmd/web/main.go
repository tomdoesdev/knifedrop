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
	if err := s.start(*seed, headless.Choice{Fight: 1, Weapon: sim.Weapons[0].ID, Offhand: sim.Offhands[0].ID}); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Open http://localhost:%d to play. Press Ctrl+C to stop.\n", *port)
	log.Fatal(http.Serve(listener, s.handler()))
}

func randomSeed() uint64 { return rand.Uint64N(1_000_000) }

type server struct {
	dir string

	mu      sync.Mutex // guards everything below
	seed    uint64
	choice  headless.Choice
	session *headless.Session
	log     []string
}

func (s *server) start(seed uint64, choice headless.Choice) error {
	setup, err := choice.Setup(seed)
	if err != nil {
		return err
	}
	session, err := headless.NewSession(s.dir, setup)
	if err != nil {
		return err
	}
	if s.session != nil {
		s.session.Close()
	}
	s.seed, s.choice, s.session, s.log = seed, choice, session, []string{sim.Event{Kind: sim.TurnStarted, Amount: 1}.String()}
	return nil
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

// locked runs one request at a time, and answers with the fight as it now
// stands, or the reason the request was refused.
func (s *server) locked(do func(*http.Request) (int, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		var answer any
		if status, err := do(r); err != nil {
			w.WriteHeader(status)
			answer = map[string]string{"error": err.Error()}
		} else {
			answer = s.view()
		}
		if err := json.NewEncoder(w).Encode(answer); err != nil {
			log.Print(err)
		}
	}
}

// newFight starts the fight that was chosen, or the last one again with the
// same seed.
func (s *server) newFight(r *http.Request) (int, error) {
	var want struct {
		headless.Choice
		Again bool `json:"again"`
	}
	if err := json.NewDecoder(r.Body).Decode(&want); err != nil {
		return http.StatusBadRequest, err
	}
	if want.Again {
		return http.StatusInternalServerError, s.start(s.seed, s.choice)
	}
	return http.StatusUnprocessableEntity, s.start(randomSeed(), want.Choice)
}

func (s *server) command(r *http.Request) (int, error) {
	var line headless.Line
	if err := json.NewDecoder(r.Body).Decode(&line); err != nil {
		return http.StatusBadRequest, err
	}
	c, err := line.Command(s.session.Fight)
	if err != nil {
		return http.StatusUnprocessableEntity, err
	}
	events, err := s.session.Do(c)
	if err != nil {
		return http.StatusUnprocessableEntity, err
	}
	for _, e := range events {
		s.log = append(s.log, e.String())
	}
	return 0, nil
}

// view is everything the page needs to draw the fight.
type view struct {
	Seed         uint64      `json:"seed"`
	File         string      `json:"file"`
	Outcome      sim.Outcome `json:"outcome"`
	Round        int         `json:"round"`
	Health       int         `json:"health"`
	MaxHealth    int         `json:"maxHealth"`
	Block        int         `json:"block"`
	Exertion     int         `json:"exertion"`
	BarSize      int         `json:"barSize"`
	Blocked      int         `json:"blocked"`
	Overexertion int         `json:"overexertion"`
	Winded       bool        `json:"winded"`
	Enemies      []enemyView `json:"enemies"`
	Hand         []cardView  `json:"hand"`
	Draw         []string    `json:"draw"` // sorted, so it doesn't give away the order
	Discard      []string    `json:"discard"`
	Graveyard    []string    `json:"graveyard"`
	Log          []string    `json:"log"`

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

	Choice   headless.Choice `json:"choice"` // what this fight was started with
	Fights   []option        `json:"fights"` // and what else you could choose
	Weapons  []option        `json:"weapons"`
	Offhands []option        `json:"offhands"`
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
}

func (s *server) view() view {
	f := s.session.Fight
	v := view{
		Seed: s.seed, File: s.session.File, Outcome: f.Outcome, Round: f.Round,
		Health: f.Health, MaxHealth: f.MaxHealth, Block: f.Block,
		Exertion: f.Exertion, BarSize: sim.BarSize, Blocked: f.Blocked,
		Overexertion: f.Overexertion, Winded: f.Winded,
		Enemies: []enemyView{}, Hand: []cardView{},
		Draw: names(f.Draw), Discard: names(f.Discard), Graveyard: names(f.Graveyard),
		Log:       append([]string{}, s.log...),
		Attention: f.Attention, Quick: !f.QuickUsed,
		CanRummage: f.Check(sim.Command{Kind: sim.Rummage}) == nil, RummageNoise: f.RummageNoise(),
		Weight: f.Weight(), Load: f.Load(),
		Satchel: itemViews(f.Satchel), Bag: len(f.Bag), Belt: []cardView{}, Baggage: itemViews(f.Baggage),
		Applied: map[sim.Slot]string{},
	}
	v.Choice = s.choice
	for i, e := range sim.Encounters {
		names := []string{}
		for _, enemy := range e.Enemies {
			names = append(names, enemy.Name())
		}
		v.Fights = append(v.Fights, option{i, e.Name + ": " + strings.Join(names, ", ")})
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
			Plan: f.Plan(e),
		})
	}
	for i, id := range f.Hand {
		v.Hand = append(v.Hand, s.card(id, sim.Command{Kind: sim.PlayCard, Index: i}))
	}
	for i, id := range f.Belt {
		v.Belt = append(v.Belt, s.card(id, sim.Command{Kind: sim.UseBelt, Index: i}))
	}
	for slot, id := range f.Applied {
		v.Applied[slot] = id.Card().Name
	}
	return v
}

// card describes a card, and works out what you could do with it right now.
func (s *server) card(id sim.CardID, use sim.Command) cardView {
	f, card := s.session.Fight, id.Card()
	c := cardView{
		ID: id, Name: card.Name, Text: card.Text, Cost: card.Cost,
		Negative: card.Play == nil, Targeted: card.Targeted, Item: card.Item(),
		Overexerts: card.Play != nil && f.WouldOverexert(id, sim.Square{}),
		Targets:    []targetView{}, Slots: []sim.Slot{},
	}
	switch {
	case card.Targeted:
		for _, e := range f.Enemies {
			use.Target = e.At
			if f.Check(use) == nil {
				c.Targets = append(c.Targets, targetView{e.At, f.Cost(id, e.At), f.WouldOverexert(id, e.At)})
			}
		}
		c.Playable = len(c.Targets) > 0
	case card.AppliesTo != nil:
		for _, slot := range f.ApplyTo(id) {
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

func itemViews(pile []sim.CardID) []itemView {
	views := []itemView{}
	for _, id := range pile {
		card := id.Card()
		views = append(views, itemView{id, card.Name, card.Text, card.Noise, card.Weight})
	}
	return views
}

func names(pile []sim.CardID) []string {
	ns := []string{}
	for _, id := range pile {
		ns = append(ns, id.Card().Name)
	}
	slices.Sort(ns)
	return ns
}
