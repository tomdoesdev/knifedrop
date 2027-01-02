package run

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight"
)

// A Scene is an exact place to start from, for tests and for trying things.
// Whatever it leaves out is as usual. Everything has its key from the pack.
type Scene struct {
	Room                    string  // one that the pack has
	Enemies                 []Stand // or a fight with this line, from the front
	Deck, Gear, Dice        []string
	Hand, Draw              []string // the first hand of the fight, and what comes after it
	Faces                   []int    // the side that each die lands on first
	Carved                  []Carved // what you put on your dice before now
	HP, Phase               *int
	Coins, Upgrades, Threat int
	Add                     core.Pack // for this scene only
}

// A Stand is one place in a line of enemies.
type Stand struct {
	ID   string
	HP   *int
	Dead bool // an empty place, which someone can be called into
}

// Carved is something on one of your dice. It counts dice and faces from 1.
type Carved struct {
	Die, Face int
	core.Carving
}

const own = "scene" // the key of a room or fight that the scene makes

// Stage starts a new run and takes it to the scene. Like a trial, it has no
// session, and a saved game can never be one.
// The steps are what happened as its fight began.
func Stage(p *core.Pack, start Start, s Scene) (*Run, []Step, error) {
	start = filled(p, start)
	if err := errors.Join(s.sane(), s.full()); err != nil {
		return nil, nil, err
	}
	p, err := s.pack(p, start.Class)
	if err != nil {
		return nil, nil, err
	}
	r, err := (&Content{p}).New(start)
	if err != nil {
		return nil, nil, err
	}
	steps, err := r.arrange(s)
	if err != nil {
		return nil, nil, err
	}
	return r, steps, nil
}

func (r *Run) arrange(s Scene) (steps []Step, err error) {
	if err := r.set(s); err != nil {
		return nil, err
	}
	if s.Room != "" || len(s.Enemies) > 0 {
		if steps, err = r.walkInto(cmp.Or(s.Room, own), s); err != nil {
			return nil, err
		}
	}
	return steps, r.validate()
}

// Full refuses an empty list where it can't mean anything. No gear does.
func (s Scene) full() error {
	for name, empty := range map[string]bool{
		"enemies": none(s.Enemies), "deck": none(s.Deck), "dice": none(s.Dice),
		"hand": none(s.Hand), "draw": none(s.Draw), "faces": none(s.Faces), "carved": none(s.Carved),
	} {
		if empty {
			return fmt.Errorf("%s is empty. Leave it out to get the usual", name)
		}
	}
	return nil
}

func none[T any](list []T) bool { return list != nil && len(list) == 0 }

// Fresh starts an ordinary run.
func Fresh(p *core.Pack, start Start) (*Run, error) { return (&Content{p}).New(filled(p, start)) }

// Filled uses the first class and chapter, unless the start names others.
func filled(p *core.Pack, start Start) Start {
	usual := (&Content{p}).First(start.Seed)
	start.Class, start.Chapter = cmp.Or(start.Class, usual.Class), cmp.Or(start.Chapter, usual.Chapter)
	return start
}

// Sane finds what contradicts itself, whatever is in the pack.
func (s Scene) sane() error {
	lucky := len(s.Hand)+len(s.Draw)+len(s.Faces) > 0
	switch {
	case s.Room != "" && len(s.Enemies) > 0:
		return errors.New("choose a room or a line of enemies, not both")
	case lucky && s.Room == "" && len(s.Enemies) == 0:
		return errors.New("a hand, a draw pile and faces need a fight")
	case len(s.Draw) > 0 && len(s.Hand) == 0:
		return errors.New("draw is what comes after hand, so set hand too")
	case len(s.Enemies) > core.MaxFoes:
		return fmt.Errorf("a fight has at most %d enemies", core.MaxFoes)
	case len(s.Enemies) > 0 && !slices.ContainsFunc(s.Enemies, func(e Stand) bool { return !e.Dead }):
		return errors.New("a fight needs an enemy that’s alive")
	}
	return nil
}

// Pack is the scene's own copy. What you own changes through the class, so a
// new run hands out the copies as it always does.
func (s Scene) pack(p *core.Pack, class string) (*core.Pack, error) {
	hero, err := s.cast(p, class)
	if err != nil {
		return nil, err
	}
	more := s.Add
	if err := s.unnamed(); err != nil {
		return nil, err
	}
	if len(s.Enemies) > 0 {
		more.Encounters, more.Rooms, more.Rewards = plus(more.Encounters), plus(more.Rooms), plus(more.Rewards)
		more.Rewards[own] = core.Reward{Name: "Nothing"}
		more.Encounters[own] = core.Encounter{Name: "Scene", Reward: own, Team: s.team()}
		more.Rooms[own] = core.Room{Kind: "fight", Text: "A scene", Encounter: own}
	}
	return p.Plus(more, map[string]core.Class{class: hero})
}

// Cast is the class, with what the scene says it starts with.
func (s Scene) cast(p *core.Pack, key string) (core.Class, error) {
	hero, ok := p.Classes[key]
	if !ok {
		hero, ok = s.Add.Classes[key]
	}
	if !ok {
		return hero, fmt.Errorf("unknown class %q", key)
	}
	for _, list := range []struct {
		to   *[]string
		want []string
	}{{&hero.Deck, s.Deck}, {&hero.Gear, s.Gear}, {&hero.Dice, s.Dice}} {
		if list.want != nil {
			*list.to = list.want
		}
	}
	return hero, nil
}

// Unnamed keeps the scene's own fight from replacing one that it adds.
func (s Scene) unnamed() error {
	_, room := s.Add.Rooms[own]
	_, fight := s.Add.Encounters[own]
	_, reward := s.Add.Rewards[own]
	if len(s.Enemies) > 0 && (room || fight || reward) {
		return fmt.Errorf("enemies make a room, a fight and a reward called %q. Give yours another name", own)
	}
	return nil
}

// Plus copies a table with room for one more, even if there was none.
func plus[T any](m map[string]T) map[string]T {
	out := map[string]T{}
	maps.Copy(out, m)
	return out
}

func (s Scene) team() (out []string) {
	for _, e := range s.Enemies {
		out = append(out, e.ID)
	}
	return out
}

// Set changes what a new run has. A phase or threat deals the table again,
// because both decide what's on it.
func (r *Run) set(s Scene) error {
	h, chapter := &r.live.Hero, r.content.p.Chapters[r.start.Chapter]
	phase := or(s.Phase, 1)
	h.HP = or(s.HP, h.HP)
	h.Coins, h.Upgrades = s.Coins, s.Upgrades
	if err := errors.Join(
		within("hp", h.HP, 1, h.MaxHP), within("coins", s.Coins, 0, 9999), within("upgrades", s.Upgrades, 0, 9999),
		within("phase", phase, 1, len(chapter.Phases)), within("threat", s.Threat, 0, len(chapter.Danger)),
	); err != nil {
		return err
	}
	if err := r.carve(s.Carved); err != nil {
		return err
	}
	if phase == 1 && s.Threat == 0 {
		return nil
	}
	r.live.Board.Phase, r.live.Board.Threat = phase-1, s.Threat
	return r.live.deal(r.content.p, r.start.Chapter)
}

// Carve does what a reward would have done before now.
func (r *Run) carve(all []Carved) error {
	dice := r.live.Hero.Dice
	for i, c := range all {
		if err := c.sane(len(dice)); err != nil {
			return fmt.Errorf("carved %d: %w", i+1, err)
		}
		d := dice[c.Die-1].With(c.Carving, c.Face)
		if !d.Known(r.content.p) {
			return fmt.Errorf("carved %d: there’s no such mark, enchant or binding", i+1)
		}
		dice[c.Die-1] = d
	}
	return nil
}

func (c Carved) sane(dice int) error {
	switch {
	case c.Carving == core.Carving{}:
		return errors.New("say which mark, enchant or binding")
	case c.OnFace():
		return errors.Join(within("die", c.Die, 1, dice), within("face", c.Face, 1, core.Faces))
	case c.Face != 0:
		return errors.New("a binding is on the whole die, so leave out face")
	}
	return within("die", c.Die, 1, dice)
}

// Or is what was written, even if that's zero, or else the usual.
func or(written *int, usual int) int {
	if written == nil {
		return usual
	}
	return *written
}

func within(name string, n, least, most int) error {
	if n < least || n > most {
		return fmt.Errorf("%s goes from %d to %d", name, least, most)
	}
	return nil
}

// WalkInto puts a room on the first stack and enters it in the usual way. It
// isn't a decision, so the scene still starts at the first one.
func (r *Run) walkInto(key string, s Scene) ([]Step, error) {
	if err := r.admits(key); err != nil {
		return nil, err
	}
	opening, err := r.opening(key, s)
	if err != nil {
		return nil, err
	}
	t := r.begin(false)
	b := &t.Board
	room := t.Copy(key)
	if covered := b.Stacks[0]; len(covered) > 0 {
		delete(b.Exposed, covered[0].ID)
	}
	b.Stacks[0] = append([]copyID{room}, b.Stacks[0]...)
	b.Expose()
	t.fighter().Opening = opening
	if err := (enterRoom{room.ID}).apply(t); err != nil {
		return nil, fault(err)
	}
	r.live, r.skipped = *t.state, t.skipped
	return t.steps, nil
}

// Admits refuses a room that a run never has on its table like this.
func (r *Run) admits(key string) error {
	p := r.content.p
	room, ok := p.Rooms[key]
	if !ok {
		return fmt.Errorf("unknown room %q", key)
	}
	kind := core.KindOf(room.Kind)
	last := r.live.Board.Phase == len(p.Chapters[r.start.Chapter].Phases)-1
	switch {
	case len(room.Outcomes) > 0:
		return fmt.Errorf("%q turns into another room before you see it. Choose one of those", key)
	case kind.Exit && !kind.Fights && last:
		return fmt.Errorf("%q goes to the next phase, and this is the last one", key)
	}
	return nil
}

func (r *Run) opening(key string, s Scene) (fight.Opening, error) {
	o := fight.Opening{Hand: s.Hand, Draw: s.Draw, Faces: s.Faces}
	p := r.content.p
	if !core.KindOf(p.Rooms[key].Kind).Fights && len(s.Hand)+len(s.Faces) > 0 {
		return o, fmt.Errorf("%q isn’t a fight, so it has no hand or dice", key)
	}
	if err := errors.Join(within("the number of cards in hand", len(s.Hand), 0, p.Rules.MaxHand), landing(s.Faces, len(r.live.Hero.Dice))); err != nil {
		return o, err
	}
	for i, e := range s.Enemies {
		hp, err := e.health(p, i+1)
		if err != nil {
			return o, err
		}
		o.HP = append(o.HP, hp)
	}
	return o, nil
}

func landing(faces []int, dice int) error {
	if len(faces) != 0 && len(faces) != dice {
		return fmt.Errorf("say which side each of your %d dice lands on", dice)
	}
	for _, side := range faces {
		if side < 1 || side > core.Faces {
			return fmt.Errorf("a die has sides 1 to %d", core.Faces)
		}
	}
	return nil
}

func (e Stand) health(p *core.Pack, rank int) (int, error) {
	most := p.Enemies[e.ID].HP
	hp := or(e.HP, most)
	switch {
	case e.Dead && e.HP != nil:
		return 0, fmt.Errorf("enemy %d is dead, so it has no hp", rank)
	case e.Dead:
		return 0, nil
	case hp < 1 || hp > most:
		return 0, fmt.Errorf("enemy %d has hp from 1 to %d. For an empty place, use dead=true", rank, most)
	}
	return hp, nil
}
