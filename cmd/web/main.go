// Command web serves a simple page for playing the prototype with a mouse.
//
// The page works out no rules of its own. It sends the same lines the headless
// files use, and draws the view it gets back.
package main

import (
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
	"knifedrop/session"
	"knifedrop/sim"
)

func main() {
	log.SetFlags(0)
	port := flag.Int("port", 7420, "where to serve the page")
	seed := flag.Uint64("seed", randomSeed(), "replays the same shuffles and enemy plans")
	dir := flag.String("dir", "runs", "where to record and save")
	flag.Parse()
	if err := session.LoadContent(); err != nil {
		log.Fatal(err)
	}
	page, err := session.Assets("page")
	if err != nil {
		log.Fatal(err)
	}

	// Only this computer can reach it.
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", *port))
	if errors.Is(err, syscall.EADDRINUSE) {
		log.Fatalf("Something is already using port %d. If the game is already running, open http://localhost:%d.\n"+
			"Otherwise, use another port: mise run web -- -port %d", *port, *port, *port+1)
	}
	if err != nil {
		log.Fatal(err)
	}
	s := &server{dir: *dir, page: page}
	if err := s.open(*seed); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Open http://localhost:%d to play. Press Ctrl+C to stop.\n", *port)
	log.Fatal(http.Serve(listener, s.handler()))
}

func randomSeed() uint64 { return rand.Uint64N(1_000_000) }

type server struct {
	dir  string
	page fs.FS

	mu      sync.Mutex // guards everything below
	session *session.Session
	log     []string
	news    int // lines the last command added
	hits    []hitView
}

// open is what you see first: the run you were on, or a new one.
func (s *server) open(seed uint64) error {
	if session.CanContinue(s.dir) {
		err := s.use(session.Continue(s.dir))
		if err == nil {
			return nil
		}
		aside, moved := session.SetAside(s.dir)
		if moved != nil {
			return fmt.Errorf("your last run can't be carried on, and it couldn't be moved out of the way: %w", errors.Join(err, moved))
		}
		log.Printf("Your last run can't be carried on, so this is a new one: %v\nThe old one is kept in %s", err, aside)
	}
	return s.start(seed, headless.Choice{})
}

func (s *server) start(seed uint64, choice headless.Choice) error {
	return s.use(session.Start(s.dir, seed, choice))
}

// use swaps to another session, if it started properly.
func (s *server) use(next *session.Session, err error) error {
	if err != nil {
		return err
	}
	if s.session != nil {
		if err := s.session.Close(); err != nil {
			log.Printf("The recording of your last run might not be complete: %v", err)
		}
	}
	s.session, s.log, s.news, s.hits = next, nil, 0, nil
	s.note(next.Opening)
	return nil
}

// canContinue says whether there's a save to go back to, now that the run has
// crashed. Otherwise, it's the one you're in.
func (s *server) canContinue() bool {
	return s.session.Crashed != nil && session.CanContinue(s.dir)
}

func (s *server) note(events []sim.Event) {
	for _, e := range events {
		s.log = append(s.log, e.String())
	}
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(s.page))
	mux.HandleFunc("GET /run", s.locked(func(*http.Request) (int, error) { return 0, nil }))
	mux.HandleFunc("POST /run", s.locked(s.newRun))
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

// newRun starts the run that was chosen, or this one again with the same seed, or
// carries on from the save.
func (s *server) newRun(r *http.Request) (int, error) {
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
		return http.StatusUnprocessableEntity, s.use(session.Continue(s.dir))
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
	was := s.session.Run.Fight
	events, err := s.session.Play(line)
	if s.session.Crashed != nil {
		return http.StatusInternalServerError, err
	}
	if events == nil && err != nil {
		return http.StatusUnprocessableEntity, err
	}
	s.note(events)
	s.news, s.hits = len(events), hitsFrom(was, events)
	if err != nil { // it happened, but saving it went wrong
		s.log = append(s.log, fmt.Sprintf("This might not be saved: %v.", err))
	}
	return 0, nil
}
