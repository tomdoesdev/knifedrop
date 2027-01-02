// Package play turns lines of text into moves, for any program that plays by
// text. It sees what a player sees, and only makes moves that the engine offers.
package play

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Line is one JSON object, which does one thing.
type line struct {
	verb  string
	words map[string]any
}

// A verb describes the words the reader and writer share. Places limit
// what a test may ask about. The engine alone decides what is legal.
// A verb with no places is a query and never makes a move.
type verb struct {
	places, fields string
	subject        subjectKind
	number         string // required branch or face
	refusal        string // message for an unavailable roll or number
}

// The subject determines how to read, match and write the value beside
// the verb. Most verbs name a single object by its position, name or ID.
type subjectKind uint8

const (
	objectSubject subjectKind = iota
	bareSubject
	rollSubject
	rewardSubject
	pairSubject
	redrawSubject
)

const outside = "table reward carve camp shop bargain smith"

var verbs = map[string]verb{
	"enter":   {places: "table"},
	"pass":    {places: "table"},
	"peek":    {places: "table", fields: "on"},
	"swap":    {places: "table", fields: "on"},
	"play":    {places: "fight", fields: "on dice modify"},
	"charge":  {places: "fight", fields: "dice"},
	"ability": {places: "fight", subject: rollSubject, refusal: "your ability can’t use that die now"},
	"hold":    {places: "fight", subject: rollSubject, refusal: "you can’t hold that die. The face that’s up has to allow it, and the die has to be there next turn"},
	"release": {places: "fight", subject: rollSubject, refusal: "you aren’t holding that die"},
	"borrow":  {places: "fight"},
	"redraw":  {places: "fight", subject: redrawSubject},
	"end":     {places: "fight", subject: bareSubject},
	"keep":    {places: "pick"},
	"claim":   {places: "reward", subject: rewardSubject},
	"carve":   {places: "carve", number: "face", refusal: "you can’t carve face %d. It has to be from 1 to 6, and something has to change"},
	"bind":    {places: "carve"},
	"decline": {places: "carve", subject: bareSubject},
	"leave":   {places: "camp shop bargain smith", subject: bareSubject},
	"buy":     {places: "shop", subject: bareSubject},
	"accept":  {places: "bargain", subject: bareSubject},
	"rest":    {places: "camp", subject: bareSubject},
	"forget":  {places: "camp"},
	"combine": {places: "smith", subject: pairSubject},
	"upgrade": {places: outside, number: "branch", refusal: "there’s no upgrade %d"},
	"stow":    {places: outside, fields: "place"},
	"unequip": {places: outside},
	"try":     {},
	"look":    {fields: "page"},
	"shot":    {},
	"close":   {},
	"expect":  {},
}

func (v verb) here(place string) bool { return slices.Contains(strings.Fields(v.places), place) }
func (v verb) takes(word string) bool {
	return word != "" && (v.number == word || slices.Contains(strings.Fields(v.fields), word))
}

func read(text []byte) (line, error) {
	var l line
	if err := json.Unmarshal(text, &l.words); err != nil || l.words == nil {
		return l, fmt.Errorf("write one JSON object, such as {\"end\":true}%s", because(err))
	}
	return l, l.sort()
}

// Because leaves out the Go types that an error can name.
func because(err error) string {
	if syntax, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		return ". " + strings.TrimPrefix(syntax.Error(), "jsontext: ")
	}
	return ""
}

// Sort finds the one thing that the line does. A check can go with another.
func (l *line) sort() error {
	found := slices.DeleteFunc(slices.Sorted(maps.Keys(l.words)), func(word string) bool {
		_, ok := verbs[word]
		return !ok || word == "expect"
	})
	switch {
	case len(found) > 1:
		return fmt.Errorf("%s need a line each", strings.Join(found, " and "))
	case len(found) == 1:
		l.verb = found[0]
	case l.has("expect"):
		l.verb = "expect"
	default:
		return fmt.Errorf("%s isn’t something to do. Use one of: %s", strings.Join(slices.Sorted(maps.Keys(l.words)), ", "), strings.Join(slices.Sorted(maps.Keys(verbs)), ", "))
	}
	return l.spelled()
}

// Spelled refuses a word that would otherwise be ignored.
func (l *line) spelled() error {
	fits := []string{l.verb, "expect"}
	if l.moves() {
		fits = append(fits, "at", "fails")
	}
	for _, word := range slices.Sorted(maps.Keys(l.words)) {
		if !slices.Contains(fits, word) && !verbs[l.verb].takes(word) {
			return fmt.Errorf("%q doesn’t go with %q", word, l.verb)
		}
	}
	return l.labelled()
}

// Labelled checks the name of a picture, even where there's no window. A test
// by text would otherwise hide a name that can't work.
func (l *line) labelled() error {
	if l.has("close") && l.words["close"] != true {
		return errors.New(`to close the window, use {"close":true}`)
	}
	if !l.has("shot") {
		return nil
	}
	if name, ok := l.words["shot"].(string); !ok || !simple.MatchString(name) {
		return errors.New("give the picture a name with letters, numbers, - and _, such as {\"shot\":\"after-hit\"}")
	}
	return nil
}

// A Wish is what a line asks for, as far as a window has to know before.
type Wish struct {
	Move, At bool // it's a move, and it says for which decision
	Close    bool
	Shot     string // the name of a picture
}

func Read(text []byte) (Wish, error) {
	l, err := read(text)
	if err != nil {
		return Wish{}, err
	}
	shot, _ := l.words["shot"].(string)
	return Wish{Move: l.moves(), At: l.has("at"), Close: l.verb == "close", Shot: shot}, nil
}

// Closes says if this is the command that closes a window, and nothing else.
func Closes(text []byte) bool {
	w, err := Read(text)
	return err == nil && w.Close
}

func (l *line) moves() bool { return verbs[l.verb].places != "" }

// Bare checks a move that has nothing to choose.
func (l *line) bare() error {
	if l.words[l.verb] != true {
		return fmt.Errorf("write {%q:true}", l.verb)
	}
	return nil
}

func (l *line) has(word string) bool { _, ok := l.words[word]; return ok }

// Whole reads a number that has to be whole.
func whole(x any) (int, bool) {
	f, ok := x.(float64)
	return int(f), ok && f == float64(int(f))
}
