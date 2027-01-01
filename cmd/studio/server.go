package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"sync"
)

//go:embed web
var webFiles embed.FS

// server answers the page, in the app's window or in a browser.
type server struct {
	busy    sync.Mutex // a save must finish before another request reads the project
	project project    // no home until it knows where that is
	problem string     // why it can't use the folder it started in

	notes  string                 // the folder for what it remembers
	choose func() (string, error) // asks you for a folder, or nothing if it can't
}

func (s *server) handler() http.Handler {
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err) // the name is wrong
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("GET /project", s.showProject)
	mux.HandleFunc("POST /project", s.chooseProject)
	mux.HandleFunc("GET /pack", s.pack)
	mux.HandleFunc("POST /pack", s.pack)
	// Other websites can send things to a server on your computer. This can change your files,
	// so it only listens to its own page.
	ours := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		ours.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v) // if the page has gone, there's nobody to tell
}
