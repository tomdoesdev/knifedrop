package engine

import (
	"slices"

	"knifedrop/engine/internal/core"
)

type Item struct {
	ID         ID
	Name, Text string
}

// View contains only disclosed facts, with no references into writable
// storage. In particular neither draw order nor a seed reaches the client.
type View struct {
	Title, LastEnemy                         string
	Gear                                     []Item
	Lantern, Hook                            bool
	Heal                                     int
	Active                                   Room
	Below                                    [3]Room
	Ability, AbilityText                     string
	Offers                                   []Card
	Number                                   int
	Decision                                 Decision
	Name, Art, Chapter, Hall                 string
	HP, MaxHP, Wins, Phase, Phases, Upgrades int
	Stacks                                   [3]Room
	Deck                                     []Card
	Combat                                   *Combat
}

type Room struct {
	Text, Prize, Benefit string
	ID                   ID
	Kind, Name           string
	Team                 []string
	Count                int
}

type Combat struct {
	NextDice                   int
	Hand                       []Card
	Foes                       []Enemy
	Rolls                      []Roll
	Turn, Block, Draw, Discard int
}

type Card struct {
	Upgrades              []Card
	ID                    ID
	Name, Art, Cost, Mark string
	Damage, Block, Bonus  int
	ExtraDice, ThenBlock  int
	Reveals               bool
}

type Enemy struct {
	ID                            ID
	Name, Art, Intent             string
	HP, MaxHP, Due, Damage, Break int
}

type Roll struct {
	ID, Die     ID
	Face, Value int
	Faces       [6]int
	Mark        string
}

type Event struct {
	Kind           string
	Source, Target ID
	Amount         int
}

type Step struct {
	Event
	Then View
}

// emit records what can be shown at the exact moment an effect lands.
// These frames have no authority and may be discarded to skip animations.
func (t *transaction) emit(e Event) {
	if !t.preview {
		t.steps = append(t.steps, Step{e, t.state.view(t.pack, t.start)})
	}
}

func (r *Run) View() View { return r.live.view(r.content.p, r.start) }
func (s *state) view(p *core.Pack, start Start) View {
	h := p.Classes[start.Class]
	ch := p.Chapters[start.Chapter]
	v := View{
		Number: s.Number, Decision: s.Decision, LastEnemy: s.LastEnemy,
		Name: h.Name, Title: h.Title, Art: h.Art, HP: s.Hero.HP, MaxHP: h.Health,
		Chapter: ch.Name, Hall: ch.Hall, Phase: s.Board.Phase + 1, Phases: len(ch.Phases),
		Wins: s.Wins, Upgrades: s.Hero.Upgrades,
	}
	for i, pile := range s.Board.Stacks {
		if len(pile) > 0 {
			v.Stacks[i] = visibleRoom(p, pile)
		}
	}
	v.Deck = s.Hero.cards(s.Hero.Deck, p)
	v.journey(s, p, start)
	ability := p.Abilities[h.Ability]
	v.Ability, v.AbilityText = ability.Name, ability.Text
	if s.Combat != nil {
		v.Combat = s.Combat.view(p, s.Hero)
		if s.Combat.Pending != nil {
			v.Offers = s.Hero.cards(s.Combat.Pending.Cards, p)
		}
	}
	return v
}

func visibleRoom(p *core.Pack, pile []copyID) Room {
	r := p.Rooms[pile[0].Key]
	room := Room{ID: pile[0].ID, Kind: r.Kind, Name: r.Name, Count: len(pile)}
	if e, ok := p.Encounters[r.Encounter]; ok {
		room.Name = e.Name
		for _, key := range e.Team {
			room.Team = append(room.Team, p.Enemies[key].Art)
		}
	}
	room.describe(p, r)
	return room
}

func (h hero) cards(list []copyID, p *core.Pack) []Card {
	out := make([]Card, 0, len(list))
	for _, x := range list {
		c := h.card(x, p)
		card := face(x.ID, c, p)
		if h.Branches[x.ID] == 0 {
			for i := range c.Branches {
				card.Upgrades = append(card.Upgrades, face(x.ID, c.With(i+1), p))
			}
		}
		out = append(out, card)
	}
	return out
}

func face(id ID, c core.Card, p *core.Pack) Card {
	// An upgrade can make payment free. No die bonus applies in that case.
	if c.Cost == "free" {
		c.Mark = ""
		c.Bonus = 0
	}
	return Card{
		ID: id, Name: c.Name, Art: c.Art, Cost: c.Cost, Mark: p.Marks[c.Mark].Name,
		Damage: c.Damage, Block: c.Block, Bonus: c.Bonus, ExtraDice: c.ExtraDice,
		ThenBlock: c.ThenBlock, Reveals: len(c.Reveal) > 0,
	}
}

func (b *battle) view(p *core.Pack, h hero) *Combat {
	c := &Combat{
		Turn: b.Turn, Block: b.Block, Hand: h.cards(b.Hand, p),
		Rolls: make([]Roll, len(b.Rolled)), Draw: len(b.Draw), Discard: len(b.Discard),
	}
	// Render the real side carvings even when two sides have the same value.
	for i, r := range b.Rolled {
		die := p.Dice[r.Die.Key]
		c.Rolls[i] = Roll{ID: r.ID, Die: r.Die.ID, Face: r.Face, Value: r.value(p), Faces: [6]int(die.Faces), Mark: p.Marks[die.Mark].Name}
	}
	c.NextDice = len(b.Pool)
	if b.Borrowed {
		c.NextDice--
	}
	for _, e := range b.Foes {
		d, m := p.Enemies[e.Key], e.plan(p)
		c.Foes = append(c.Foes, Enemy{ID: e.ID, Name: d.Name, Art: d.Art, HP: e.HP, MaxHP: d.HP, Intent: m.Name, Damage: m.Damage, Due: e.Due, Break: max(0, m.Threshold-e.Taken)})
	}
	return c
}

// Loss is health lost by the target. Incoming is the health the player
// would lose by ending the turn afterward. Uncertain leaves Incoming open.
type Forecast struct {
	Loss, Incoming                 int
	Kill, Lethal, Uncertain, Break bool
}

// Forecast answers "play this, then stop". Use ordinary resolution until a
// new decision or a hidden draw. Never run a second implementation of hits.
func (r *Run) Forecast(c Command) (Forecast, error) {
	if r.live.Decision != Fight || !slices.Contains(r.Choices(), c) {
		return Forecast{}, ErrInvalid
	}
	t := r.begin(true)
	if err := t.resolve(c); err != nil {
		return Forecast{}, err
	}
	f := Forecast{Break: t.broke}
	if c.Target != 0 {
		before := r.live.Combat.health(c.Target)
		after := t.Combat.health(c.Target)
		f.Loss, f.Kill = before-after, after == 0
	}
	if t.Decision == Pick {
		f.Uncertain = true
		return f, nil
	}
	if c.Action != "end" && t.Decision == Fight {
		t.endTurn()
	}
	f.Incoming = r.live.Hero.HP - t.Hero.HP
	f.Lethal = t.Hero.HP == 0
	return f, nil
}

func (b *battle) health(id ID) int {
	if b == nil {
		return 0
	}
	for _, e := range b.Foes {
		if e.ID == id {
			return e.HP
		}
	}
	return 0
}
