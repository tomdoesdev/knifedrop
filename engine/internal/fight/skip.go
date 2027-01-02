package fight

import (
	"errors"
	"fmt"
)

// A Skip is an effect that went wrong, and that the fight went on without. It's
// for whoever wrote it. It can name something hidden, so players never see it.
type Skip struct{ Effect, When, Why string }

func (s Skip) String() string { return fmt.Sprintf("%s on %s: %s", s.Effect, s.When, s.Why) }

var errEndless = errors.New("too many reactions")

// An origin is where an author wrote something, such as cards.jab.
type origin struct{ table, key string }

// Name is how the loader would name the effect too.
func (l listener) name() string {
	word := "effect"
	if l.from.table == "moves" {
		word = "part"
	}
	return fmt.Sprintf("%s.%s %s %d", l.from.table, l.from.key, word, l.Index+1)
}

func (t *Resolver) leaveOut(l listener, why error) {
	t.Skip(Skip{l.name(), l.effect.When, why.Error()})
}
