// Command headless runs fights from JSON Lines files and says which ones went
// as expected. With no files named, it runs everything in scenarios/.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"knifedrop/headless"
	"knifedrop/session"
	"knifedrop/sim"
)

func main() {
	log.SetFlags(0)
	if err := session.LoadDebugContent(); err != nil {
		log.Fatal(err)
	}
	files := os.Args[1:]
	if len(files) == 0 {
		files, _ = filepath.Glob("scenarios/*.jsonl") // only fails on a bad pattern
	}
	if len(files) == 0 {
		log.Fatal("there are no files to run")
	}
	failed := 0
	for _, name := range files {
		r, err := runFile(name)
		if err != nil {
			failed++
			fmt.Printf("FAIL  %v\n", err)
			continue
		}
		fmt.Printf("ok    %s (%s, fight %d, round %d, %d health)\n", name, r.Outcome, r.Number, r.Fight.Round, r.Health)
	}
	if failed > 0 {
		log.Fatalf("%d of %d failed", failed, len(files))
	}
}

func runFile(name string) (*sim.Run, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return headless.Run(name, bytes.NewReader(b))
}
