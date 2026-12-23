// Command web serves a simple page for playing the prototype with a mouse.
//
// The page works out no rules of its own. It sends the same lines the headless
// files use, and draws the view it gets back.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"sync"
	"syscall"

	"knifedrop/headless"
	"knifedrop/sim"
)

//go:embed page
var files embed.FS

func main() {
	log.SetFlags(0)
	port := flag.Int("port", 7420, "where to serve the page")
	seed := flag.Uint64("seed", randomSeed(), "replays the same shuffles and enemy plans")
	dir := flag.String("dir", "runs", "where to record and save")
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
	s := &server{dir: *dir}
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
	news    int // lines the last command added
	hits    []hitView
	goesOn  bool // the journey you're on has further to go
}

// open is what you see first: the run you were on, or a new one. Starting a new
// one would replace a save that can't be read, so that waits for you to choose.
func (s *server) open(seed uint64) error {
	first := headless.Choice{Fight: headless.PracticeFight() + 1, Adventurer: sim.Adventurers()[0].ID, Weapon: sim.Weapons()[0].ID, Offhand: sim.Offhands()[0].ID}
	if !headless.CanContinue(s.dir) {
		return s.start(seed, first)
	}
	err := s.use(headless.Continue(s.dir))
	if err != nil {
		log.Printf("Your last run can't be carried on, so this is a practice fight instead: %v", err)
		first.Fight = headless.PracticeFight()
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
	s.session, s.log, s.news, s.hits, s.goesOn = session, nil, 0, nil, false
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
	page, err := fs.Sub(files, "page")
	if err != nil {
		panic(err) // only if the folder's name is wrong above
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(page))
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
	was := s.session.Run.Fight
	events, err := s.session.Do(c)
	if s.session.Crashed != nil {
		return http.StatusInternalServerError, err
	}
	if events == nil && err != nil {
		return http.StatusUnprocessableEntity, err
	}
	s.note(events)
	s.news, s.hits, s.goesOn = len(events), hitsFrom(was, events), line.GoesOn(s.session.Run, events)
	if err != nil { // it happened, but saving it went wrong
		s.log = append(s.log, fmt.Sprintf("This might not be saved: %v.", err))
	}
	return 0, nil
}
