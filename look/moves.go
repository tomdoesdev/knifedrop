package look

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"

	"knifedrop/internal/luafile"
)

// How everyone moves is written in Lua, in assets/look/moves. It isn't with the cards, because then
// changing how a punch looks would change the version of the rules, and old recordings with it.
// docs/look/building.md explains each word.

// moving is everything those files say.
type moving struct {
	poses     map[string]map[string]Turns // by who it's for, and then its name
	clips     map[string]Clip
	sounds    map[string]string // what each clip sounds like, if it isn't its own name
	ends      map[string]string // the finisher for each clip
	finishers map[string]Finisher
	ubers     map[string]Uber // by enemy
	escape    Escape
	dread     Dread
	named     map[string]Effect // every effect
	foeClips  map[string]Clip
	uses
}

// Finisher is how a blow looks when it kills someone.
type Finisher struct {
	Each Shot
	Last Shot // when that's the end of the fight
	Uber Shot // when it's someone who's worth it
}

// Uber is someone who gets torn apart when they die, such as a Keeper.
type Uber struct {
	Blood string // the colour of whatever's inside them
}

// Escape is how long each part of getting out of the cell takes, in milliseconds.
type Escape struct {
	Arrives float64 `json:"arrives"` // the stranger, at the gate
	Unlocks float64 `json:"unlocks"`
	Opens   float64 `json:"opens"`
	Waits   float64 `json:"waits"`   // before you run
	Speed   float64 `json:"speed"`   // how far you run in each one
	Lingers float64 `json:"lingers"` // the stranger, after you've gone
}

// Shot is how a finisher's filmed.
type Shot struct {
	Swing   string  `json:"swing"`    // the clip to use instead, or nothing to keep the same one
	Zoom    float64 `json:"zoom"`     // how many times bigger everyone gets
	Speed   float64 `json:"speed"`    // how fast time goes as it lands. 1 is as usual
	SlowFor float64 `json:"slow_for"` // how long that lasts, in milliseconds
	Early   float64 `json:"early"`    // how long before it lands that starts, so you see it coming
	Throws  float64 `json:"throws"`   // how far back it knocks them
	Lifts   float64 `json:"lifts"`    // how high, if it knocks them off their feet
	Dims    float64 `json:"dims"`     // how much darker the room gets. 1 is all the way
	Tears   float64 `json:"tears"`    // how long after it lands they're torn apart, in milliseconds
	Lingers float64 `json:"lingers"`  // how long time's slow for when they are
}

// Sound is what a clip sounds like.
func (l *Look) Sound(clip string) string {
	if sound := l.moving.sounds[clip]; sound != "" {
		return sound
	}
	return clip
}

// Finisher is what to show when a swing for a card kills someone, if there's anything.
func (l *Look) Finisher(card, clip string) (Finisher, bool) {
	name := l.acting[Cards][card].Finisher
	if name == "" {
		name = l.moving.ends[clip]
	}
	f, ok := l.moving.finishers[name]
	return f, ok
}

// Uber is what happens to an enemy when they die, if they're worth it.
func (l *Look) Uber(enemy string) (Uber, bool) {
	u, ok := l.moving.ubers[enemy]
	return u, ok
}

// Escape is how you get out of the cell.
func (l *Look) Escape() Escape { return l.moving.escape }

// words is what each word in the files means. They get what was written after it.
func (m *moving) words() luafile.Words {
	return luafile.Words{
		"pose": m.pose, "clip": m.clip, "finisher": m.finisher, "uber": m.uber, "escape": m.escapes, "dread": m.dreads,
		"movement": m.movement, "usual": m.usually, "effect": m.effect, "moment": m.moment,
		"card": m.acts(Cards), "item": m.acts(Items), "ability": m.acts(Abilities), "aura": m.aura, "enemy": m.enemy,
	}
}

func (m *moving) pose(b []byte) error {
	var p struct {
		ID     string           `json:"id"`
		Bodies map[string]Turns `json:"bodies"`
	}
	if err := luafile.Strictly(b, &p); err != nil {
		return err
	}
	for who, turns := range p.Bodies {
		if m.poses[who] == nil {
			m.poses[who] = map[string]Turns{}
		}
		if err := once(m.poses[who], p.ID, turns); err != nil {
			return err
		}
	}
	return nil
}

func (m *moving) clip(b []byte) error {
	var c struct {
		ID       string `json:"id"`
		Who      string `json:"who"` // "foe" if it's for enemies, and not for you
		Sound    string `json:"sound"`
		Finisher string `json:"finisher"`
		Steps    Clip   `json:"steps"`
	}
	if err := luafile.Strictly(b, &c); err != nil {
		return err
	}
	if len(c.Steps) == 0 {
		return fmt.Errorf("%q needs some steps", c.ID)
	}
	if c.Who == "foe" {
		return once(m.foeClips, c.ID, c.Steps)
	}
	m.sounds[c.ID], m.ends[c.ID] = c.Sound, c.Finisher
	return once(m.clips, c.ID, c.Steps)
}

func (m *moving) finisher(b []byte) error {
	f := struct {
		ID string `json:"id"`
		Shot
		Last json.RawMessage `json:"last"`
		Uber json.RawMessage `json:"uber"`
	}{Shot: Shot{Zoom: 1, Speed: 1}}
	if err := luafile.Strictly(b, &f); err != nil {
		return err
	}
	last, wrong := f.but(f.Last)
	uber, worse := f.but(f.Uber)
	if err := errors.Join(f.check(), wrong, worse); err != nil {
		return fmt.Errorf("%q: %w", f.ID, err)
	}
	return once(m.finishers, f.ID, Finisher{Each: f.Shot, Last: last, Uber: uber})
}

// but is the same shot, apart from whatever's different.
func (s Shot) but(different json.RawMessage) (Shot, error) {
	if len(different) == 0 {
		return s, nil
	}
	if err := luafile.Strictly(different, &s); err != nil {
		return s, err
	}
	return s, s.check()
}

func (m *moving) uber(b []byte) error {
	var u struct {
		Enemies []string `json:"enemies"`
		Blood   string   `json:"blood"`
	}
	if err := luafile.Strictly(b, &u); err != nil {
		return err
	}
	if _, err := Hex(u.Blood); err != nil {
		return fmt.Errorf("%q: blood: %w", u.Enemies, err)
	}
	for _, enemy := range u.Enemies {
		if err := once(m.ubers, enemy, Uber{Blood: u.Blood}); err != nil {
			return err
		}
	}
	return nil
}

func (m *moving) escapes(b []byte) error {
	if err := luafile.Strictly(b, &m.escape); err != nil {
		return err
	}
	if e := m.escape; min(e.Arrives, e.Unlocks, e.Opens, e.Waits, e.Speed, e.Lingers) <= 0 {
		return errors.New("every part of an escape has to be more than 0")
	}
	return nil
}

// check is for numbers that would stop the game, or show you what's past the edge of the room.
func (s Shot) check() error {
	if s.Speed <= 0 || s.Zoom < 1 {
		return errors.New("speed has to be more than 0, and zoom has to be at least 1")
	}
	return nil
}

// once is for things that can only be written in one place.
func once[T any](all map[string]T, id string, it T) error {
	if id == "" {
		return errors.New("it needs an id")
	}
	if _, ok := all[id]; ok {
		return fmt.Errorf("there are two of %q", id)
	}
	all[id] = it
	return nil
}

// readMoves reads every Lua file in a folder. The error says where to look.
func readMoves(files fs.FS, folder string) (*moving, error) {
	m := &moving{
		poses: map[string]map[string]Turns{}, clips: map[string]Clip{}, sounds: map[string]string{},
		ends: map[string]string{}, finishers: map[string]Finisher{}, ubers: map[string]Uber{},
		named: map[string]Effect{}, foeClips: map[string]Clip{}, uses: newUses(),
	}
	names, err := fs.Glob(files, path.Join(folder, "*.lua"))
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		if err := luafile.Run(files, name, m.words()); err != nil {
			return nil, err
		}
	}
	return m, m.check()
}

// check makes sure that everything that's named is there.
func (m *moving) check() error {
	var wrong []error
	for _, clip := range slices.Sorted(maps.Keys(m.ends)) {
		wrong = append(wrong, m.hasFinisher(clip, m.ends[clip]))
	}
	for _, id := range slices.Sorted(maps.Keys(m.finishers)) {
		f := m.finishers[id]
		wrong = append(wrong, m.hasSwing(id, f.Each), m.hasSwing(id, f.Last), m.hasSwing(id, f.Uber))
	}
	for _, id := range slices.Sorted(maps.Keys(m.named)) {
		wrong = append(wrong, m.checkLayers(m.named[id]))
	}
	return errors.Join(append(wrong, m.checkUses())...)
}

func (m *moving) hasClips(who string, clips ...string) error {
	for _, clip := range clips {
		if m.clips[clip].Lands() == 0 {
			return fmt.Errorf("moves: %s needs a clip called %q, with a step marked \"hit\"", who, clip)
		}
	}
	return nil
}

func (m *moving) hasSwing(id string, s Shot) error {
	if s.Swing == "" {
		return nil
	}
	return m.hasClips(id, s.Swing)
}

func (m *moving) hasFinisher(who, id string) error {
	if _, ok := m.finishers[id]; id != "" && !ok {
		return fmt.Errorf("moves: %s needs a finisher called %q", who, id)
	}
	return nil
}
