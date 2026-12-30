// Command compare stops at the first divergent scenario step, before a
// changed hand or roll can produce a cascade of unrelated differences.
package main

import (
	"bytes"
	"fmt"
	"knifedrop/headless"
	"knifedrop/session"
	"knifedrop/sim"
	"log"
	"os"
	"slices"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("supply a JSONL scenario")
	}
	cat, err := session.LoadDebugContent()
	if err != nil {
		log.Fatal(err)
	}
	for _, file := range os.Args[1:] {
		if err := compare(cat, file); err != nil {
			log.Fatalf("%s: %v", file, err)
		}
	}
	fmt.Printf("Matched %d reference replays\n", len(os.Args)-1)
}

func compare(cat *sim.Catalog, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	steps, err := parseSteps(data)
	if err != nil {
		return err
	}
	return headless.Compare(headless.Reference(cat), headless.Reference(cat), steps)
}

// Keep JSONL command boundaries in diagnostic prefixes.
func parseSteps(data []byte) ([][]byte, error) {
	var steps [][]byte
	lines := bytes.Split(data, []byte{'\n'})
	for _, raw := range slices.DeleteFunc(lines, func(line []byte) bool { return len(bytes.TrimSpace(line)) == 0 }) {
		line, err := headless.Parse(raw)
		if err != nil {
			return nil, err
		}
		if setup(line) || len(steps) > 0 {
			steps = append(steps, raw)
		}
	}
	if len(steps) == 0 {
		return nil, fmt.Errorf("no setup")
	}
	return steps, nil
}

// Skip prose before the initial setup. Preserve all later assertions.
func setup(line headless.Line) bool {
	return line.Setup != nil || line.Start != nil || line.Run != nil || line.Load != nil
}
