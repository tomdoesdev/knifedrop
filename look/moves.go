package look

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// How you move is written in Lua, in assets/look/moves. It isn't with the cards, because then
// changing how a punch looks would change the version of the rules, and old recordings with it.
// docs/look/building.md explains each word.

// moving is everything those files say.
type moving struct {
	poses     map[string]map[string]Turns // by who it's for, and then its name
	clips     map[string]Clip
	sounds    map[string]string // what each clip sounds like, if it isn't its own name
	ends      map[string]string // the finisher for each clip
	cards     map[string]Moved
	finishers map[string]Finisher
	ubers     map[string]Uber // by enemy
}

// Moved is how you move for a card.
type Moved struct {
	Swings   []string // a clip for each blow. After the last, it goes back to the first
	Finisher string   // instead of its swing's own
}

// Swing is the clip for one of a card's blows, counting from 0.
func (m Moved) Swing(n int) string { return m.Swings[n%len(m.Swings)] }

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

// Moves is how you move for a card, if anything says.
func (l *Look) Moves(card string) (Moved, bool) {
	m, ok := l.moving.cards[card]
	return m, ok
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
	name := l.moving.cards[card].Finisher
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

// MovingCards is every card that says how you move.
func (l *Look) MovingCards() []string { return slices.Sorted(maps.Keys(l.moving.cards)) }

// words is what each word in the files means. They get what was written after it.
func (m *moving) words() map[string]func([]byte) error {
	return map[string]func([]byte) error{"pose": m.pose, "clip": m.clip, "finisher": m.finisher, "moves": m.move, "uber": m.uber}
}

func (m *moving) pose(b []byte) error {
	var p struct {
		ID     string           `json:"id"`
		Bodies map[string]Turns `json:"bodies"`
	}
	if err := strictly(b, &p); err != nil {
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
		Sound    string `json:"sound"`
		Finisher string `json:"finisher"`
		Steps    Clip   `json:"steps"`
	}
	if err := strictly(b, &c); err != nil {
		return err
	}
	if len(c.Steps) == 0 {
		return fmt.Errorf("%q needs some steps", c.ID)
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
	if err := strictly(b, &f); err != nil {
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
	if err := strictly(different, &s); err != nil {
		return s, err
	}
	return s, s.check()
}

func (m *moving) uber(b []byte) error {
	var u struct {
		Enemies []string `json:"enemies"`
		Blood   string   `json:"blood"`
	}
	if err := strictly(b, &u); err != nil {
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

// check is for numbers that would stop the game, or show you what's past the edge of the room.
func (s Shot) check() error {
	if s.Speed <= 0 || s.Zoom < 1 {
		return errors.New("speed has to be more than 0, and zoom has to be at least 1")
	}
	return nil
}

func (m *moving) move(b []byte) error {
	var c struct {
		Cards    []string `json:"cards"`
		Swings   []string `json:"swings"`
		Finisher string   `json:"finisher"`
	}
	if err := strictly(b, &c); err != nil {
		return err
	}
	if len(c.Swings) == 0 {
		return fmt.Errorf("%q needs some swings", c.Cards)
	}
	for _, card := range c.Cards {
		if err := once(m.cards, card, Moved{Swings: c.Swings, Finisher: c.Finisher}); err != nil {
			return err
		}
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

// strictly reads something, and doesn't let a spelling mistake go past.
func strictly(b []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(into)
}

// readMoves reads every Lua file in a folder. The error says where to look.
func readMoves(files fs.FS, folder string) (*moving, error) {
	m := &moving{
		poses: map[string]map[string]Turns{}, clips: map[string]Clip{}, sounds: map[string]string{},
		ends: map[string]string{}, cards: map[string]Moved{}, finishers: map[string]Finisher{}, ubers: map[string]Uber{},
	}
	names, err := fs.Glob(files, path.Join(folder, "*.lua"))
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		if err := m.run(files, name); err != nil {
			return nil, err
		}
	}
	return m, m.check()
}

// run is one file. It gets nothing to use but the words, so all it can do is describe things.
func (m *moving) run(files fs.FS, name string) error {
	text, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	for word, means := range m.words() {
		L.SetGlobal(word, L.NewFunction(func(L *lua.LState) int {
			if err := written(L.CheckTable(1), means); err != nil {
				L.RaiseError("%s: %v", word, err)
			}
			return 0
		}))
	}
	f, err := L.Load(strings.NewReader(string(text)), name)
	if err != nil {
		return err
	}
	L.Push(f)
	if err := L.PCall(0, 0, nil); err != nil {
		return plain(err)
	}
	return nil
}

func written(table *lua.LTable, means func([]byte) error) error {
	b, err := json.Marshal(plainly(table))
	if err != nil {
		return err
	}
	return means(b)
}

// plain is what went wrong, without the whole of what Lua was doing.
func plain(err error) error {
	if e, ok := errors.AsType[*lua.ApiError](err); ok {
		return errors.New(e.Object.String())
	}
	return err
}

// plainly is something from Lua as Go would have it.
func plainly(v lua.LValue) any {
	switch v := v.(type) {
	case *lua.LTable:
		return fromTable(v)
	case lua.LNumber:
		return float64(v)
	case lua.LString:
		return string(v)
	case lua.LBool:
		return bool(v)
	}
	return nil
}

func fromTable(t *lua.LTable) any {
	if t.Len() > 0 {
		var list []any
		for i := range t.Len() {
			list = append(list, plainly(t.RawGetInt(i+1)))
		}
		return list
	}
	named := map[string]any{}
	t.ForEach(func(k, v lua.LValue) { named[k.String()] = plainly(v) })
	return named
}

// check makes sure that everything that's named is there.
func (m *moving) check() error {
	var wrong []error
	for _, card := range slices.Sorted(maps.Keys(m.cards)) {
		wrong = append(wrong, m.hasClips(card, m.cards[card].Swings...), m.hasFinisher(card, m.cards[card].Finisher))
	}
	for _, clip := range slices.Sorted(maps.Keys(m.ends)) {
		wrong = append(wrong, m.hasFinisher(clip, m.ends[clip]))
	}
	for _, id := range slices.Sorted(maps.Keys(m.finishers)) {
		f := m.finishers[id]
		wrong = append(wrong, m.hasSwing(id, f.Each), m.hasSwing(id, f.Last), m.hasSwing(id, f.Uber))
	}
	return errors.Join(wrong...)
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
