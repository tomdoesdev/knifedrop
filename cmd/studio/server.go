package main

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"knifedrop/look"
)

//go:embed web
var webFiles embed.FS

const pictures = "assets/look"

// server answers the page, in the app's window or in a browser.
type server struct {
	project sync.RWMutex            // a multi-file save must finish before another request reads it
	builder atomic.Pointer[builder] // nothing until it knows where the project is
	notes   string                  // the folder for what it remembers, such as your unsaved work
	choose  func() (string, error)  // asks you for a folder
}

func (s *server) handler() http.Handler {
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err) // the name is wrong
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("POST /ask", s.ask)
	mux.HandleFunc("GET /core", s.core)
	mux.HandleFunc("POST /core", s.core)
	mux.HandleFunc("GET /look.json", func(w http.ResponseWriter, r *http.Request) { s.show(w, r, pictures+"/look.json") })
	mux.HandleFunc("GET /pictures/{kind}/{name}", s.picture)
	mux.HandleFunc("GET /people/{who}/{part}", s.person)
	mux.HandleFunc("GET /work", s.sendWork)
	mux.HandleFunc("GET /recovery/{copy}/work", s.sendWork)
	mux.HandleFunc("PUT /recovery/{copy}/work", s.keepWork)
	mux.HandleFunc("PUT /work", s.keepWork)
	// Other websites can send things to a server on your computer. This can change your files,
	// so it only listens to its own page.
	ours := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache") // you might have just drawn a picture
		ours.ServeHTTP(w, r)
	})
}

func (s *server) ask(w http.ResponseWriter, r *http.Request) {
	var q question
	a := answer{Error: "every number has to be a whole number"}
	if json.NewDecoder(r.Body).Decode(&q) == nil {
		a = s.answer(q)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(a) // if the page has gone, there's nobody to tell
}

func (s *server) answer(q question) answer {
	if q.Do == "choose" {
		return s.chooseProject()
	}
	b := s.builder.Load()
	if b == nil {
		return answer{Lost: true, Error: "it doesn't know where your Knifedrop folder is"}
	}
	// Each preview compiles its own catalog. Only project edits need
	// exclusive access, from reading the revision through the final write.
	if strings.HasPrefix(q.Do, "save") || q.Do == "remove deck" || q.Do == "export" {
		s.project.Lock()
		defer s.project.Unlock()
	} else {
		s.project.RLock()
		defer s.project.RUnlock()
	}
	return b.answer(q)
}

// show sends a file from the project.
func (s *server) show(w http.ResponseWriter, r *http.Request, name string) {
	b := s.builder.Load()
	if b == nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, os.DirFS(b.home), name)
}

func (s *server) picture(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	id := r.PathValue("name")
	if strings.ContainsAny(id, "/\\") || !fs.ValidPath(id) {
		http.Error(w, "invalid picture name", http.StatusBadRequest)
		return
	}
	name := path.Join(pictures, kind, id+".png")
	b := s.builder.Load()
	if b == nil || !slices.Contains([]string{"cards", "coins", "symbols", "inline"}, kind) {
		http.NotFound(w, r)
		return
	}
	if _, err := fs.Stat(os.DirFS(b.home), name); err != nil && kind == "cards" {
		name = path.Join(pictures, look.NoPicture+".png")
	}
	s.show(w, r, name)
}

// person is one part of someone, such as an arm.
func (s *server) person(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("who") + "/" + r.PathValue("part")
	if !fs.ValidPath(name) || path.Ext(name) != ".png" {
		http.NotFound(w, r)
		return
	}
	s.show(w, r, path.Join(pictures, "people", name))
}

func (s *server) sendWork(w http.ResponseWriter, r *http.Request) {
	name, err := s.recoveryFile(r.PathValue("copy"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	state, err := readWork(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.PathValue("copy") == "" {
		_, _ = w.Write(state.Work)
		return
	}
	state.Copies = recoveryCopies(s.workFile())
	_ = json.NewEncoder(w).Encode(state)
}

func (s *server) keepWork(w http.ResponseWriter, r *http.Request) {
	work, err := io.ReadAll(r.Body)
	id := r.PathValue("copy")
	state := recovery{Work: work}
	if err == nil && id != "" {
		state = recovery{}
		err = json.Unmarshal(work, &state)
		state.Copy = id
	}
	if err == nil {
		state, err = s.storeWork(state, id != "")
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if id != "" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(state)
		return
	}
	// Unlike net/http, the macOS Wails scheme replies 501 if the handler
	// returns without writing anything. Acknowledge the completed rename.
	w.WriteHeader(http.StatusOK)
}
