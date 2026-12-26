// Command cards is the half of the card builder that knows the rules. It reads cards from their
// Lua files, says what a change would do, and saves it. The page is in web/, and starts this.
// They talk in lines of JSON, one for each question and one for each answer.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

const contentFolder = "assets/content"

// question is something the page asks.
type question struct {
	Num    int        `json:"num"`
	Do     string     `json:"do"`
	Card   draft      `json:"card"`
	Was    string     `json:"was"`  // the card's Lua when the page read it
	From   source     `json:"from"` // where a new card comes from
	Prices []newPrice `json:"prices"`
}

// answer has the same number as its question.
type answer struct {
	Num    int    `json:"num"`
	Error  string `json:"error,omitempty"`
	Result any    `json:"result,omitempty"`
}

func main() {
	log.SetFlags(0)
	b := &builder{folder: contentFolder, home: "."}
	in := bufio.NewScanner(os.Stdin)
	out := json.NewEncoder(os.Stdout)
	for in.Scan() {
		if err := out.Encode(b.answer(in.Bytes())); err != nil {
			log.Fatal(err)
		}
	}
	if err := in.Err(); err != nil {
		log.Fatal(err)
	}
}

func (b *builder) answer(line []byte) answer {
	var q question
	if err := json.Unmarshal(line, &q); err != nil {
		return answer{Num: q.Num, Error: "every number has to be a whole number"}
	}
	result, err := b.do(q)
	if err != nil {
		return answer{Num: q.Num, Error: err.Error()}
	}
	return answer{Num: q.Num, Result: result}
}

func (b *builder) do(q question) (any, error) {
	switch q.Do {
	case "cards":
		return b.everything()
	case "try":
		return b.try(q.Card, q.Was, q.Prices...)
	case "save":
		return b.save(q.Card, q.Was)
	case "try new":
		return b.tryNew(q.Card, q.From, q.Prices...)
	case "save new":
		return b.saveNew(q.Card, q.From)
	case "try prices":
		return b.tryPrices(q.Prices)
	case "save prices":
		return b.savePrices(q.Prices)
	}
	return nil, fmt.Errorf("there's nothing called %q to do", q.Do)
}
