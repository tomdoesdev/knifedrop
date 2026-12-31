package look

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"knifedrop/internal/luafile"
)

// A movement is a word that everyone shares, such as "strike" or "cast". A card or an enemy only says
// the word, and whoever's doing it has a clip of their own for it. So a new card never needs a new
// clip, and a new character only needs their own version of each word.

// Movement is one of those words.
type Movement struct {
	ID    string            `json:"id"`
	Name  string            `json:"name"`
	Says  string            `json:"says"`  // what it looks like, in words
	Group string            `json:"group"` // the kind of movement it is, such as light blows
	Stays bool              `json:"stays"` // you do it from where you are, instead of going over to them
	Clips map[string]string `json:"clips"` // by who does it: their ID, or "you" or "foe" for everyone else like them

	Shows // unless whatever uses it says something else
}

// Shows is the effects that something has. Each is the ID of an effect, or None.
type Shows struct {
	Target  string `json:"target"`  // on whoever it reaches
	Self    string `json:"self"`    // on whoever does it
	Between string `json:"between"` // from one to the other
}

// None is for something that has no effect, even if its movement usually does.
const None = "none"

// over is these, and then the movement's for any that are left out.
func (s Shows) over(usual Shows) Shows {
	return Shows{Target: cmp.Or(s.Target, usual.Target), Self: cmp.Or(s.Self, usual.Self), Between: cmp.Or(s.Between, usual.Between)}
}

// Acting is how someone does something, such as play a card.
type Acting struct {
	Moves    []string `json:"moves"`    // a movement for each blow. After the last, it goes back to the first
	Finisher string   `json:"finisher"` // instead of its clip's own
	Shows
}

// Move is the movement for one of its blows, counting from 0.
func (a Acting) Move(n int) string { return a.Moves[n%len(a.Moves)] }

// Usual is the movement for anything that doesn't say.
type Usual struct {
	Attack  string `json:"attack"`
	Defend  string `json:"defend"`
	Other   string `json:"other"`
	Rest    string `json:"rest"`    // your ability
	Shoot   string `json:"shoot"`   // an enemy's attack from far away
	Prepare string `json:"prepare"` // an enemy doing something that isn't an attack
}

// Foe is how an enemy does each kind of thing. Anything that's left out is as usual.
type Foe struct {
	ID      string `json:"id"`
	Attack  Acting `json:"attack"`
	Heavy   Acting `json:"heavy"` // an attack that it had to wind up for. It's like the others if this is left out
	Prepare Acting `json:"prepare"`
}

// Worn is how an aura or a memory fragment looks.
type Worn struct {
	ID     string `json:"id"`
	Lasts  string `json:"lasts"`  // on whoever has it, for as long as they do
	Gained string `json:"gained"` // on whoever just got it
	Hurts  string `json:"hurts"`  // when it hurts someone. It can come from whoever you hit
}

// Kinds of things that say how they move, and which effects they have.
const (
	Cards     = "card"
	Items     = "item"
	Abilities = "ability" // by adventurer
)

// Moments are things that look the same whatever caused them.
var Moments = []string{"healed", "block", "blocked", "stopped"}

type uses struct {
	movements map[string]Movement
	usual     Usual
	acting    map[string]map[string]Acting // by kind, and then ID
	foes      map[string]Foe
	worn      map[string]Worn
	moments   map[string]string
}

func newUses() uses {
	return uses{
		movements: map[string]Movement{}, foes: map[string]Foe{}, worn: map[string]Worn{}, moments: map[string]string{},
		acting: map[string]map[string]Acting{Cards: {}, Items: {}, Abilities: {}},
	}
}

func (u *uses) movement(b []byte) error {
	var m Movement
	if err := luafile.Strictly(b, &m); err != nil {
		return err
	}
	if m.Name == "" || m.Clips["you"] == "" || m.Clips["foe"] == "" {
		return fmt.Errorf("%q needs a name, and clips for you and foe", m.ID)
	}
	return once(u.movements, m.ID, m)
}

func (u *uses) usually(b []byte) error { return luafile.Strictly(b, &u.usual) }

// acts reads how one kind of thing is done.
func (u *uses) acts(kind string) func(b []byte) error {
	return func(b []byte) error {
		var a struct {
			ID string `json:"id"`
			Acting
		}
		if err := luafile.Strictly(b, &a); err != nil {
			return err
		}
		return once(u.acting[kind], a.ID, a.Acting)
	}
}

func (u *uses) enemy(b []byte) error {
	var f Foe
	if err := luafile.Strictly(b, &f); err != nil {
		return err
	}
	if len(f.Heavy.Moves) == 0 && f.Heavy.Shows == (Shows{}) {
		f.Heavy = f.Attack
	}
	return once(u.foes, f.ID, f)
}

func (u *uses) aura(b []byte) error {
	var w Worn
	if err := luafile.Strictly(b, &w); err != nil {
		return err
	}
	return once(u.worn, w.ID, w)
}

func (u *uses) moment(b []byte) error {
	var m struct{ ID, Effect string }
	if err := luafile.Strictly(b, &m); err != nil {
		return err
	}
	if !slices.Contains(Moments, m.ID) {
		return fmt.Errorf("there's no moment called %q. They are %s", m.ID, strings.Join(Moments, ", "))
	}
	return once(u.moments, m.ID, m.Effect)
}

// Acts is what's written about how something's done. It leaves out whatever would be as usual.
func (l *Look) Acts(kind string) map[string]Acting { return maps.Clone(l.acting[kind]) }

// Worn is how every aura and memory fragment looks, if anything says.
func (l *Look) Worn() map[string]Worn { return maps.Clone(l.worn) }

// Foes is every enemy that has its own way of doing something.
func (l *Look) Foes() map[string]Foe { return maps.Clone(l.foes) }

// Movements is every word there is.
func (l *Look) Movements() map[string]Movement { return maps.Clone(l.movements) }

// Movement is one of them.
func (l *Look) Movement(id string) Movement { return l.movements[id] }

// Usual is how anything that doesn't say is done.
func (l *Look) Usual() Usual { return l.usual }

// Acting is how a card, an item or an ability is done. usual is the movement if it doesn't say.
func (l *Look) Acting(kind, id, usual string) Acting { return l.acting[kind][id].usually(usual) }

func (a Acting) usually(move string) Acting {
	if len(a.Moves) == 0 {
		a.Moves = []string{move}
	}
	return a
}

// Attacks is how an enemy hits you.
func (l *Look) Attacks(enemy string, heavy, shoots bool) Acting {
	f, usual := l.foes[enemy], l.usual.Attack
	if shoots {
		usual = l.usual.Shoot
	}
	if heavy {
		return f.Heavy.usually(usual)
	}
	return f.Attack.usually(usual)
}

// Prepares is how an enemy does something that isn't an attack.
func (l *Look) Prepares(enemy string) Acting { return l.foes[enemy].Prepare.usually(l.usual.Prepare) }

// Clip is someone's own version of a movement.
func (l *Look) Clip(who *Puppet, movement string) string {
	clips := l.movements[movement].Clips
	return cmp.Or(clips[who.ID], clips[who.group()])
}

// Shown is the effects of one blow, counting from 0.
func (l *Look) Shown(a Acting, n int) Shows { return a.over(l.movements[a.Move(n)].Shows) }

// Wears is how an aura looks for as long as someone has it.
func (l *Look) Wears(aura string) (Effect, bool) { return l.Effect(l.worn[aura].Lasts) }

// Gains is how an aura looks as someone gets it.
func (l *Look) Gains(aura string) (Effect, bool) { return l.Effect(l.worn[aura].Gained) }

// Hurts is how an aura or a fragment looks as it hurts someone.
func (l *Look) Hurts(id string) (Effect, bool) { return l.Effect(l.worn[id].Hurts) }

// Moment is how something looks whatever caused it.
func (l *Look) Moment(id string) (Effect, bool) { return l.Effect(l.moments[id]) }

// The rest makes sure that everything that's named is there, and is the right kind.

func (m *moving) checkUses() error {
	var wrong []error
	for _, id := range slices.Sorted(maps.Keys(m.movements)) {
		wrong = append(wrong, m.checkShows(id, m.movements[id].Shows))
	}
	for _, kind := range []string{Cards, Items, Abilities} {
		for _, id := range slices.Sorted(maps.Keys(m.acting[kind])) {
			wrong = append(wrong, m.checkActing(id, m.acting[kind][id]))
		}
	}
	for _, id := range slices.Sorted(maps.Keys(m.foes)) {
		f := m.foes[id]
		wrong = append(wrong, m.checkActing(id, f.Attack), m.checkActing(id, f.Heavy), m.checkActing(id, f.Prepare))
	}
	for _, id := range slices.Sorted(maps.Keys(m.worn)) {
		w := m.worn[id]
		wrong = append(wrong, m.hasEffect(id, w.Lasts, Lasting), m.hasEffect(id, w.Gained, AroundOne), m.hasEffect(id, w.Hurts, AroundOne, FromTo))
	}
	for _, id := range Moments {
		wrong = append(wrong, m.hasEffect(id, m.moments[id], AroundOne))
	}
	return errors.Join(append(wrong, m.checkUsual())...)
}

func (m *moving) checkUsual() error {
	u := m.usual
	if u == (Usual{}) && len(m.movements) == 0 {
		return nil // there's nothing to move
	}
	return m.hasMovements("usual", u.Attack, u.Defend, u.Other, u.Rest, u.Shoot, u.Prepare)
}

func (m *moving) checkActing(id string, a Acting) error {
	return errors.Join(m.hasMovements(id, a.Moves...), m.hasFinisher(id, a.Finisher), m.checkShows(id, a.Shows))
}

func (m *moving) checkShows(id string, s Shows) error {
	return errors.Join(m.hasEffect(id, s.Target, AroundOne), m.hasEffect(id, s.Self, AroundOne), m.hasEffect(id, s.Between, FromTo))
}

func (m *moving) hasMovements(who string, ids ...string) error {
	for _, id := range ids {
		if _, ok := m.movements[id]; !ok {
			return fmt.Errorf("moves: %s needs a movement called %q", who, id)
		}
	}
	return nil
}

func (m *moving) hasEffect(who, id string, reaches ...Reach) error {
	if id == "" || id == None {
		return nil
	}
	e, ok := m.named[id]
	if !ok {
		return fmt.Errorf("moves: %s needs an effect called %q", who, id)
	}
	if !slices.Contains(reaches, e.Reach()) {
		return fmt.Errorf("moves: %s can't use the effect %q there, because it's %s", who, id, e.Reach())
	}
	return nil
}

// checkClips makes sure that everyone has a clip for every movement, and that it lands.
func (l *Look) checkClips() error {
	var wrong []error
	for _, id := range slices.Sorted(maps.Keys(l.movements)) {
		clips := l.movements[id].Clips
		for _, who := range slices.Sorted(maps.Keys(clips)) {
			if !l.lands(who, clips[who]) {
				wrong = append(wrong, fmt.Errorf("moves: %s needs a clip for %s called %q, with a step marked \"hit\"", id, who, clips[who]))
			}
		}
	}
	return errors.Join(wrong...)
}

// lands is whether someone has a clip that does. Nothing here says which group one person is in.
func (l *Look) lands(who, clip string) bool {
	yours, theirs := l.You.Clips[clip].Lands() > 0, l.Foe.Clips[clip].Lands() > 0
	return who != "foe" && yours || who != "you" && theirs
}
