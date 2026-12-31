// Command studio edits the game's Lua. It checks a change with the game's own loader, tries it in a
// deal and a fight, and saves it. It opens in its own window, or build it with "-tags server" to use
// it in a browser. The page is in web/.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	only := flag.Bool("fingerprint", false, "say which version of the code this is, for building the app")
	flag.Parse()
	if err := start(*only); err != nil {
		log.Fatal(err)
	}
}

func start(onlyFingerprint bool) error {
	if onlyFingerprint {
		print, err := fingerprint(os.DirFS("."))
		fmt.Println(print)
		return err
	}
	notes, err := notesFolder()
	if err != nil {
		return err
	}
	s := &server{notes: notes}
	s.findProject()
	return open(s)
}
