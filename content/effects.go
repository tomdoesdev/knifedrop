package content

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A Hook is a moment that an effect can wait for. The loader, the fight and
// the words all ask this one list, so everything about a moment is in its row.
type Hook struct {
	Name, Kind, Label string
	When, Foe         string // the words for your effects, and for an enemy's
	Die               string // the words for the effects on a die, if they're different
	For               string // what can wait for it: card, binding, enchant, gear, aura or enemy
	Aimed             bool   // the moment is between you and one enemy
	Enemy             string // for one that isn't aimed: "maybe" there's an enemy, or a "dead" one
	Paid              string // whose effects can ask about the dice behind it: "yours", "its" or "both"
	Everyone          bool   // both sides hear it, whoever it's about
	YourTurn          bool   // it always comes in your own turn
	Daily             bool   // it comes once a turn
	Once              bool   // whoever has the effect meets it one time
}

// Dice says if there are dice behind this moment for an effect on this kind
// of thing. An enemy hears about them from the other side, and an aura can be
// on either.
func (h Hook) Dice(kind string) bool {
	switch kind {
	case "enemy":
		return h.Paid == "its" || h.Paid == "both"
	case "aura":
		return h.Paid != ""
	}
	return h.Paid == "yours" || h.Paid == "both"
}

// Spares says if one of your effects has an enemy to leave out.
func (h Hook) Spares() bool { return h.Aimed || h.Enemy == "maybe" }

// An Action is what an effect does. Fixed and Percent say which way it
// changes the size of a hit. One that changes a hit and has neither stops it.
type Action struct {
	Name, Kind, Label, Sign string
	Verb, Noun              string // "gain" and "block", for what someone gets or loses
	Harm                    bool   // it reaches the other side unless the effect says who
	Side                    string // player or enemy, if it can only happen to them
	One                     bool   // it moves somebody, so it happens to one at a time
	Bare, Counted           bool   // it needs no amount, or always needs one
	Price                   string // name in the designer's prices, empty for an unpriced effect
	On                      string // the only moment it can happen in, if there's just one
	Most                    int    // the largest amount, unless it's the usual one
	Fixed, Percent          int
	apply                   func(Receiver, Request) error
}

func (a Action) most() int { return cmp.Or(a.Most, 999) }

// Usual is who an effect reaches when it doesn't say.
func (a Action) Usual() string {
	switch {
	case a.Side == "player":
		return a.Side
	case a.Harm:
		return "target"
	}
	return "self"
}

// A Reach is who an effect happens to, from the side of whatever has it.
type Reach struct{ Name, Label string }

// Receiver lets the registry select an operation without importing fight
// state into the loader. Only Go implements it. Lua returns plain requests.
type Receiver interface {
	Hit(Request) error
	Lose(Request) error
	Drain(Request) error
	Block(Request) error
	Last(Request) error
	Heal(Request) error
	Grant(Request) error
	Cleanse(Request) error
	Draw(Request) error
	Roll(Request) error
	Grow(Request) error
	Delay(Request) error
	Interrupt(Request) error
	Dispel(Request) error
	Push(Request) error
	Pull(Request) error
	Swap(Request) error
}

// Apply follows the same row used by validation, descriptions and Studio.
// Invalid or incomplete definitions must never silently skip a reaction.
func (r Request) Apply(to Receiver) error {
	a := ActionOf(r.Op)
	if a.apply == nil {
		return fmt.Errorf("no implementation for %q", r.Op)
	}
	return a.apply(to, r)
}

var hooks = []Hook{
	{Name: "power", Kind: "modify", Label: "Hits you deal",
		When: "When you hit", Foe: "When it hits",
		For: "card binding enchant gear aura enemy", Aimed: true, Paid: "yours"},
	{Name: "incoming", Kind: "modify", Label: "Hits you take",
		When: "When you’re hit", Foe: "When it’s hit",
		For: "gear aura enemy", Aimed: true, Paid: "its"},
	{Name: "played", Kind: "after", Label: "Card played",
		When: "When you play a card", Foe: "When you play a card", Die: "When you spend it",
		For: "card binding enchant gear aura enemy", Aimed: true, Paid: "both", Everyone: true, YourTurn: true},
	{Name: "hit", Kind: "after", Label: "Attack lands",
		When: "After a direct hit", Foe: "After its attack lands",
		For: "card binding enchant gear aura enemy", Aimed: true, Paid: "yours", YourTurn: true},
	{Name: "struck", Kind: "after", Label: "Attacked",
		When: "After an attack hits you", Foe: "After an attack hits it",
		For: "gear aura enemy", Aimed: true, Paid: "its"},
	{Name: "hurt", Kind: "after", Label: "Health lost",
		When: "After you lose health", Foe: "After it loses health",
		For: "gear aura enemy", Enemy: "maybe", Paid: "both"},
	{Name: "broken", Kind: "after", Label: "Move stopped",
		When: "After you stop a move", Foe: "After its move is stopped",
		For: "card binding enchant gear aura enemy", Aimed: true, Paid: "both"},
	{Name: "fallen", Kind: "after", Label: "Enemy dies",
		When: "After an enemy dies", Foe: "After another enemy dies",
		For: "card binding enchant gear aura enemy", Enemy: "dead", Paid: "both", Everyone: true},
	{Name: "crossed", Kind: "after", Label: "Changes places",
		Foe: "After it changes places with another enemy",
		For: "aura enemy", Paid: "its"},
	{Name: "died", Kind: "after", Label: "Dies",
		Foe: "When it dies",
		For: "aura enemy", Paid: "its", Once: true},
	{Name: "rolled", Kind: "after", Label: "Die rolled",
		When: "When you roll a die", Die: "When you roll it",
		For: "binding gear aura", Paid: "yours", YourTurn: true},
	{Name: "held", Kind: "after", Label: "Die held",
		When: "When a turn starts with a die you held", Die: "Each turn you hold it",
		For: "enchant", Paid: "yours", YourTurn: true},
	{Name: "turn", Kind: "after", Label: "Turn starts",
		When: "At the start of your turn", Foe: "At the start of your turn",
		For: "gear aura enemy", Everyone: true, YourTurn: true, Daily: true},
	{Name: "turn_end", Kind: "after", Label: "Turn ends",
		When: "At the end of your turn", Foe: "At the end of your turn",
		For: "gear aura enemy", Everyone: true, Daily: true},
	{Name: "gained", Kind: "after", Label: "Gained",
		When: "When you get this", Foe: "When it gets this",
		For: "aura", Once: true},
	{Name: "grown", Kind: "after", Label: "Gained again",
		When: "When you get more of this", Foe: "When it gets more of this",
		For: "aura"},
	{Name: "ending", Kind: "after", Label: "Ending",
		When: "Before this effect is removed", Foe: "Before this effect is removed",
		For: "aura", Once: true},
	{Name: "timeout", Kind: "after", Label: "Time runs out",
		When: "Before this effect expires", Foe: "Before this effect expires",
		For: "aura", Once: true},
	{Name: "ended", Kind: "after", Label: "Ended",
		When: "After this effect is removed", Foe: "After this effect is removed",
		For: "aura", Once: true},
	{Name: "cured", Kind: "after", Label: "Cured",
		When: "After this effect is cured", Foe: "After this effect is cured",
		For: "aura", Once: true},
	{Name: "expire", Kind: "after", Label: "Expires",
		When: "When this effect expires", Foe: "When this effect expires",
		For: "aura", Once: true},
}

var actions = []Action{
	{Name: "add", Kind: "modify", Label: "Bigger hit", Sign: "damage", Fixed: 1},
	{Name: "reduce", Kind: "modify", Label: "Smaller hit", Sign: "shield", Fixed: -1},
	{Name: "boost", Kind: "modify", Label: "Bigger hit, by a percentage", Sign: "damage", Percent: 1},
	{Name: "weaken", Kind: "modify", Label: "Smaller hit, by a percentage", Sign: "shield", Percent: -1},
	{Name: "stop", Kind: "modify", Label: "Stop the hit", Sign: "shield"},
	{Name: "damage", Kind: "after", Label: "Deal damage", Sign: "damage", Verb: "take", Noun: "damage", Harm: true, Price: "damage", apply: Receiver.Hit},
	{Name: "lose", Kind: "after", Label: "Lose health, past block and guards", Sign: "hurt", Verb: "lose", Noun: "health", Harm: true, apply: Receiver.Lose},
	{Name: "drain", Kind: "after", Label: "Take health past block and guards, and recover as much", Sign: "hurt", Verb: "lose", Noun: "health", Harm: true, Counted: true, apply: Receiver.Drain},
	{Name: "block", Kind: "after", Label: "Gain block", Sign: "block", Verb: "gain", Noun: "block", Price: "block", apply: Receiver.Block},
	{Name: "lasting", Kind: "after", Label: "Gain block that lasts", Sign: "shield", Verb: "gain", Noun: "lasting block", apply: Receiver.Last},
	{Name: "heal", Kind: "after", Label: "Recover health", Sign: "heal", Verb: "recover", Noun: "health", Price: "heal", apply: Receiver.Heal},
	{Name: "aura", Kind: "after", Label: "Give an aura", Sign: "star", Verb: "gain", Bare: true, apply: Receiver.Grant},
	{Name: "cleanse", Kind: "after", Label: "Remove an aura", Sign: "clear", Verb: "lose", Bare: true, apply: Receiver.Cleanse},
	{Name: "draw", Kind: "after", Label: "Draw cards", Sign: "card", Side: "player", Counted: true, apply: Receiver.Draw},
	{Name: "roll", Kind: "after", Label: "Roll extra dice", Sign: "die", Side: "player", Counted: true, apply: Receiver.Roll},
	{Name: "grow", Kind: "after", Label: "Raise the number on a die you held", Sign: "die", Side: "player", Counted: true, On: "held", Most: Highest, apply: Receiver.Grow},
	{Name: "delay", Kind: "after", Label: "Delay a move", Sign: "delay", Side: "enemy", Harm: true, Counted: true, apply: Receiver.Delay},
	{Name: "interrupt", Kind: "after", Label: "Interrupt a move that allows it", Sign: "break", Side: "enemy", Harm: true, Bare: true, apply: Receiver.Interrupt},
	{Name: "dispel", Kind: "after", Label: "End a guard that allows it", Sign: "clear", Side: "enemy", Harm: true, Bare: true, apply: Receiver.Dispel},
	{Name: "push", Kind: "after", Label: "Move an enemy toward the back, one place at a time", Sign: "push", Side: "enemy", One: true, Harm: true, Counted: true, apply: Receiver.Push},
	{Name: "pull", Kind: "after", Label: "Move an enemy toward the front, one place at a time", Sign: "drag", Side: "enemy", One: true, Harm: true, Counted: true, apply: Receiver.Pull},
	{Name: "swap", Kind: "after", Label: "Move an enemy to a place, and whoever is there to where it was", Sign: "swap", Side: "enemy", One: true, Harm: true, Bare: true, apply: Receiver.Swap},
}

var reaches = []Reach{
	{"target", "The other side: the enemy you hit, or whoever hit you"},
	{"self", "Whoever has the effect"},
	{"player", "The player"},
	{"others", "Every enemy except this one and the target"},
	{"enemies", "Every enemy"},
	{"all", "The player and every enemy"},
	{"passed", "Only for crossed: the enemy that this one changed places with"},
}

// Return detached lists so a designer's draft cannot change the registry.
func Hooks() []Hook     { return slices.Clone(hooks) }
func Actions() []Action { return slices.Clone(actions) }
func Reaches() []Reach  { return slices.Clone(reaches) }

func ActionOf(id string) Action {
	for _, a := range actions {
		if a.Name == id {
			return a
		}
	}
	return Action{}
}

// Moving is when an enemy gets to one part of its move. Nobody writes this
// one, so it isn't in the list.
var moving = Hook{Name: "move", Kind: "after", Label: "Part of a move", For: "move", Aimed: true}

func HookOf(id string) Hook {
	if id == moving.Name {
		return moving
	}
	for _, h := range hooks {
		if h.Name == id {
			return h
		}
	}
	return Hook{}
}

// An Effect is what one owner does with something that can happen. The owner
// says when, how often, to whom and under what check. What happens is a
// shared effect, an operation or a script. An amount here replaces the
// shared one.
type Effect struct {
	Effect, When, To       string
	Every                  int    // only the third time, the sixth and so on
	Limit                  string // at most once for each card, turn or fight
	Only                   Check
	Near                   Near
	Rank                   int // whoever stands there, in place of to
	Place                  int // where a swap goes
	Script, Op, Aura, Text string
	Die                    string // the kind to roll, or else the same as your first
	Amount                 int
	Turns                  int  // how long an aura lasts, in place of its own time, or how long a die stays
	Flat                   bool // the same amount however many stacks an aura has
}

// Reaches is who the effect happens to, also when the author left it out. Ask
// about the meaning of an effect, because a shared one doesn't know by itself.
func (e Effect) Reaches() string {
	if e.Rank > 0 {
		return "rank"
	}
	return cmp.Or(e.To, ActionOf(e.Op).Usual())
}

// A Shared effect only says what happens, so anything can use it at any time.
type Shared struct {
	Script, Op, Aura, Die, Text string
	Amount, Turns, Place        int
}

// Meaning fills in what a shared effect does. The pack keeps what the author
// wrote, so Studio never copies a shared effect into everything that uses it.
func (p *Pack) Meaning(e Effect) Effect {
	s, ok := p.Effects[e.Effect]
	if !ok {
		return e
	}
	e.Script, e.Op, e.Aura, e.Die = s.Script, s.Op, s.Aura, cmp.Or(e.Die, s.Die)
	e.Amount, e.Turns, e.Place = cmp.Or(e.Amount, s.Amount), cmp.Or(e.Turns, s.Turns), cmp.Or(e.Place, s.Place)
	if e.Amount == s.Amount && e.Turns == s.Turns && e.Place == s.Place && e.Die == s.Die {
		e.Text = cmp.Or(e.Text, s.Text) // another number or die needs other words
	}
	return e
}

// Check the actual operation returned by Lua just as strictly as a table.
func (p *Pack) checkRequest(req Request) error {
	switch {
	case req.Op == "":
		return errors.New("say what this does with op")
	case ActionOf(req.Op).Name == "":
		return fmt.Errorf("unknown operation %s", req.Op)
	case req.Amount != min(max(0, req.Amount), ActionOf(req.Op).most()):
		return fmt.Errorf("amount must be from 0 to %d", ActionOf(req.Op).most())
	case req.Turns != min(max(0, req.Turns), MaxTurns):
		return fmt.Errorf("turns must be from 0 to %d", MaxTurns)
	case ActionOf(req.Op).Side == "enemy" && ActionOf(req.Op).Bare && req.Amount > 0:
		return fmt.Errorf("%s has no amount", req.Op)
	case req.Turns > 0 && req.Op != "aura" && req.Op != "roll":
		return errors.New("only an aura or a die can last for some turns")
	}
	return cmp.Or(req.checkPlace(), p.checkDie(req), p.checkAura(req))
}

func (r Request) checkPlace() error {
	switch {
	case r.Op != "swap" && r.Place != 0:
		return errors.New("only swap has a place")
	case r.Op == "swap" && (r.Place < 1 || r.Place > MaxFoes):
		return fmt.Errorf("swap needs a place from 1 to %d", MaxFoes)
	}
	return nil
}

// A number that grows past the highest leaves a rest, which becomes a die of
// its own. So that kind of die needs a face for any rest.
func (p *Pack) checkDie(req Request) error {
	d, ok := p.Dice[req.Die]
	switch {
	case req.Die == "":
		return nil
	case req.Op != "roll" && req.Op != "grow":
		return errors.New("only roll and grow can name a die")
	case !ok:
		return fmt.Errorf("unknown die %s", req.Die)
	case req.Op == "grow" && !d.plain():
		return fmt.Errorf("what’s left can’t become %s, because that die needs each number from 1 to 6, and no marks, enchants or binding", req.Die)
	}
	return nil
}

func (p *Pack) checkAura(req Request) error {
	if req.Aura == "" {
		if req.Op == "aura" {
			return errors.New("say which aura to give")
		}
		return nil
	}
	if req.Op != "aura" && req.Op != "cleanse" {
		return errors.New("only aura and cleanse can name an aura")
	}
	if _, ok := p.Auras[req.Aura]; !ok {
		return fmt.Errorf("unknown aura %s", req.Aura)
	}
	return nil
}

// Foe says if the effect is on an enemy's side.
func (h holder) foe() bool { return h.kind == "enemy" || h.kind == "move" }

// A holder is what has an effect. Words says that it describes itself, as an
// aura with its own text does, so its effects never need theirs.
type holder struct {
	kind    string
	words   bool
	unaimed bool // a card that asks for no target
	grid    bool // an item that can have neighbours
}

func unknownHook(when string) string {
	if when == "" {
		return "say when this happens with when"
	}
	return "unknown hook " + when
}

// Each holder names its kind, because a moment that never comes to it would
// make an effect that silently does nothing.
func (p *Pack) validateEffects(v *checks, id string, h holder, effects []Effect) {
	for i, e := range effects {
		p.validateEffect(v, fmt.Sprintf("%s effect %d", id, i+1), h, e)
	}
}

func (p *Pack) validateEffect(v *checks, at string, h holder, e Effect) {
	hook := HookOf(e.When)
	if hook.Name == "" {
		v.want(false, at, unknownHook(e.When))
		return
	}
	v.want(slices.Contains(strings.Fields(hook.For), h.kind), at, fmt.Sprintf("%s never happens to this kind of thing (%s)", e.When, h.kind))
	v.want(e.To == "" || slices.ContainsFunc(reaches, func(r Reach) bool { return r.Name == e.To }), at, "unknown value for to: "+e.To)
	v.want(e.Rank >= 0 && e.Rank <= MaxFoes && (e.Rank == 0 || e.To == ""), at, fmt.Sprintf("rank is from 1 to %d, and takes the place of to", MaxFoes))
	v.want(e.To != "passed" || e.When == "crossed", at, "only crossed has someone who was passed")
	e.pace(v, at, h)
	p.checkMeaning(v, at, h, e)
	p.checkWords(v, at, h, e)
	e.Only.reachable(v, at, h, hook)
	e.Only.validate(v, at, p)
	e.Near.validate(v, at, h, p.Meaning(e), p)
}

func (p *Pack) checkMeaning(v *checks, at string, h holder, e Effect) {
	if e.Effect != "" {
		refs(v, at, p.Effects, e.Effect)
		v.want(e.Script == "" && e.Op == "" && e.Aura == "", at, "choose a shared effect or an operation")
		if _, ok := p.Effects[e.Effect]; !ok {
			return
		}
	}
	e = p.Meaning(e)
	if e.Script != "" {
		v.want(e.Op == "" && e.Amount == 0 && e.Aura == "" && e.Die == "" && e.Turns == 0 && e.Place == 0, at, "choose script or operation")
		p.checkScript(v, at, h, e)
		return
	}
	p.checkOperation(v, at, h, e)
}

func (p *Pack) checkOperation(v *checks, at string, h holder, e Effect) {
	if _, err := p.Operation(e, 0, Sight{}); err != nil {
		v.want(false, at, err.Error())
		return
	}
	p.checkGift(v, at, h, e)
	a := ActionOf(e.Op)
	v.want(!a.Counted || e.Strength(1) > 0, at, e.Op+" needs an amount")
	v.want(a.suits(h, e), at, a.sides())
	e.checkReach(v, at, h.foe() || HookOf(e.When).Aimed)
	e.checkDrain(v, at, h)
	v.want(!e.stuck(), at, e.Op+" can never move whoever is at this rank")
}

// Stuck is a move that the line never has room for.
func (e Effect) stuck() bool {
	return e.Op == "swap" && e.Rank == e.Place || e.Op == "pull" && e.Rank == 1 || e.Op == "push" && e.Rank == MaxFoes
}

// Some auras can't be removed, and some only make sense from an enemy.
func (p *Pack) checkGift(v *checks, at string, h holder, e Effect) {
	given := p.Auras[e.Aura]
	v.want(e.Op != "aura" || !p.idle(given, h, e), at, e.Aura+" would do nothing to whoever gets it here, because it only works on enemies. If something else looks for it, say so in its text")
	v.want(e.Op != "cleanse" || !given.Kept, at, "nothing can remove "+e.Aura+", because it’s kept")
	v.want(e.Op != "aura" || given.Ends != "giver" || h.foe() || h.kind == "aura", at, "only an enemy can give an aura that ends with its giver")
}

// Idle is an aura that does nothing for whoever gets it. It only gets in the way of
// moves, and there that would always mean the player, or it waits for a moment that
// the player never has. Its own words can say what else it's for.
func (p *Pack) idle(a Aura, h holder, gives Effect) bool {
	to := gives.Reaches()
	if h.kind == "aura" || to == "all" || a.Text != "" || len(a.Effects) == 0 {
		return false
	}
	enemy := slices.Contains([]string{"enemies", "others", "rank", "passed"}, to) || to != "player" && (to == "self") == h.foe()
	return !slices.ContainsFunc(a.Effects, func(e Effect) bool { return p.Meaning(e).works(enemy) })
}

// Works says if an effect of an aura can do anything when an enemy has it, or you do.
func (e Effect) works(enemy bool) bool {
	if enemy {
		return ActionOf(e.Op).Side != "enemy" || e.Reaches() != "target"
	}
	return HookOf(e.When).When != "" && (ActionOf(e.Op).Side != "enemy" || e.Reaches() != "self")
}

// Nobody knows what a script does before it runs. Try it once for the wrong
// kind of operation. It may well refuse a number it would never get, or
// return one that only makes sense with a real number.
func (p *Pack) checkScript(v *checks, at string, h holder, e Effect) {
	refs(v, at, p.Scripts, e.Script)
	aimed := h.foe() || HookOf(e.When).Aimed
	v.want(aimed || e.To != "" || e.Rank > 0, at, "say who this reaches with to")
	v.want(aimed || e.To != "target", at, e.When+" has no target")
	v.want(e.When != "died" || e.To != "self", at, "the dead can’t have anything, so say who this reaches with to")
	if script, ok := p.Scripts[e.Script]; ok {
		p.tryScript(v, at, h, e, script)
	}
}

func (p *Pack) tryScript(v *checks, at string, h holder, e Effect, script Script) {
	var req Request
	if err := script.Call(&req, 1, Sight{}.lua(p)); err != nil || req == (Request{}) {
		return
	}
	a := ActionOf(req.Op)
	req.Amount = min(max(0, req.Amount), a.most())
	if err := p.checkRequest(req); err != nil {
		v.want(false, at, err.Error())
		return
	}
	err := req.fits(e)
	v.want(err == nil, at, fmt.Sprint(err))
	e.Op = req.Op
	v.want(a.suits(h, e), at, a.sides())
	e.checkDrain(v, at, h)
	v.want(!h.unaimed || e.When != "played" || !a.Harm || e.To != "" || e.Rank > 0, at, "its script needs a target, so say who this reaches with to")
	if h.kind == "move" {
		e.Amount = max(1, req.Amount)
		e.checkPart(v, at)
	}
}

// Players learn what something does from its words alone. The game can't
// write them for a script, or for anything that turns on a hidden aura.
func (p *Pack) checkWords(v *checks, at string, h holder, e Effect) {
	own, e := e.Text, p.Meaning(e)
	if h.words {
		return
	}
	v.want(e.Script == "" || e.Text != "", at, "a script needs text, so that players know what it does")
	p.checkSecrets(v, at, e.Only, own)
	given := p.Auras[e.Aura]
	v.want(e.Op != "aura" || !given.Hidden || len(given.Effects) == 0 || e.Text != "", at, "giving a hidden aura that has effects needs text")
}

// CheckSecrets finds a check that only its author can put into words.
func (p *Pack) checkSecrets(v *checks, at string, c Check, text string) {
	v.want(!p.Auras[c.Aura].Hidden || text != "", at, "a check for a hidden aura needs its own text")
	v.want(c.Tag == "" || text != "", at, "a check for a tag needs its own text")
}

// Suits says if an operation can happen to whoever the effect names. An aura
// can be on either side, so only what never makes sense is a mistake there.
func (a Action) suits(h holder, e Effect) bool {
	to := e.Reaches()
	switch a.Side {
	case "player":
		return to == "player"
	case "enemy":
		wrong := map[string]string{"enemy": "target", "move": "target", "aura": ""}
		other, ok := wrong[h.kind]
		if !ok {
			other = "self"
		}
		return to != "player" && to != "all" && to != other
	}
	return true
}

func (a Action) sides() string {
	if a.Side == "player" {
		return a.Name + " always happens to the player, so leave out to or use player"
	}
	return a.Name + " only works on an enemy, so choose one with to"
}

// Everything an enemy has can aim at the player. Yours needs a moment that
// is about one enemy.
func (e Effect) checkReach(v *checks, at string, aimed bool) {
	a := ActionOf(e.Op)
	v.want(e.To == "" && e.Rank == 0 || a.Kind == "after", at, e.Op+" changes the hit itself, so it can’t say who it reaches")
	v.want(aimed || e.To != "" || e.Rank > 0 || !a.Harm, at, "say who this reaches with to")
	v.want(aimed || e.To != "target", at, e.When+" has no target")
	v.want(e.When != "died" || e.Reaches() != "self", at, "the dead can’t have anything, so say who this reaches with to")
}

// Nobody gets better by taking health from themselves. Whoever gave an aura
// gets the health, so an aura can take it from whoever has it.
func (e Effect) checkDrain(v *checks, at string, h holder) {
	if e.Op != "drain" || h.kind == "aura" {
		return
	}
	to := e.Reaches()
	own, use := "player", "enemies, others or target"
	if h.foe() {
		own, use = "enemies", "others, rank or player"
	}
	v.want(to != "self" && to != "all" && to != own, at, "drain can’t take health from whoever gets it, so use "+use)
	v.want(e.When != "died", at, "the dead can’t recover health, so use lose")
}

func (p *Pack) shared(v *checks) {
	for id, s := range named("effects", p.Effects) {
		if s.Script != "" {
			refs(v, id, p.Scripts, s.Script)
			v.want(s.Op == "" && s.Amount == 0 && s.Aura == "" && s.Die == "" && s.Turns == 0 && s.Place == 0, id, "choose script or operation")
			continue
		}
		err := p.checkRequest(Request{Op: s.Op, Amount: s.Amount, Aura: s.Aura, Die: s.Die, Turns: s.Turns, Place: s.Place})
		v.want(err == nil, id, fmt.Sprint(err))
	}
}

// Operation is the only way a hook obtains an effect. A script gets a
// number and a copy of what it can see, and never the live state.
func (p *Pack) Operation(e Effect, amount int, see Sight) (Request, error) {
	e = p.Meaning(e)
	req := Request{Op: e.Op, Amount: e.Amount, Aura: e.Aura, Die: e.Die, Turns: e.Turns, Place: e.Place}
	var err error
	if e.Script != "" {
		req, err = p.Call(e.Script, amount, see)
	} else {
		err = p.checkRequest(req)
	}
	if err != nil {
		return Request{}, err
	}
	if req == (Request{}) {
		return req, nil
	}
	return req, req.fits(e)
}

// Fits refuses a moment that an operation can't happen in, several enemies when it
// moves them, and an operation that still leaves something open. Several would undo
// what the one before did.
func (r Request) fits(e Effect) error {
	a := ActionOf(r.Op)
	if HookOf(e.When).Kind != a.Kind || a.On != "" && a.On != e.When {
		return fmt.Errorf("%s cannot run on %s", r.Op, e.When)
	}
	if a.One && slices.Contains([]string{"enemies", "others", "all"}, e.To) {
		return fmt.Errorf("%s moves one enemy at a time, so use target, self, passed or rank", r.Op)
	}
	if r.Op == "grow" && r.Die == "" {
		return errors.New("name a die for what’s left when the number would go past 6")
	}
	return nil
}

// Targeted says if the player has to choose an enemy for this card.
func (p *Pack) Targeted(c Card) bool {
	if c.Sweeps() {
		return false
	}
	if c.Aim || c.Attacks() || c.Delay > 0 || c.Interrupt || c.Dispel {
		return true
	}
	return slices.ContainsFunc(c.Effects, p.aims)
}

// Aims says if an effect needs the player to have chosen an enemy.
func (p *Pack) aims(e Effect) bool {
	to := p.Meaning(e).Reaches()
	return e.When == "played" && (e.Only.On == "target" || len(e.Only.Ranks) > 0 || to == "target" || to == "others")
}

// An item has to say what it does, with an effect or the cards that it adds.
// Any class can find any item, so those cards can't belong to just one.
func (p *Pack) equipment(v *checks, id string, g Gear) {
	v.want(g.Name != "" && (p.says(g.Effects) || len(g.Cards) > 0), id, "need a name, and cards or an effect that players can read")
	refs(v, id, p.Cards, g.Cards...)
	for _, key := range g.Cards {
		v.want(p.Cards[key].Class == "", id, "only a card for every class can come with an item, not "+key)
	}
	p.validateEffects(v, id, holder{kind: "gear", grid: p.grid(g)}, g.Effects)
}

func (p *Pack) listeners(v *checks) {
	p.shared(v)
	p.auras(v)
	for id, g := range named("gear", p.Gear) {
		p.equipment(v, id, g)
	}
	for id, c := range named("cards", p.Cards) {
		p.validateEffects(v, id, holder{kind: "card", unaimed: !p.Targeted(c)}, c.Effects)
		c.possible(v, id)
		waits := slices.ContainsFunc(c.Effects, func(e Effect) bool { return e.When == "hit" || e.When == "power" })
		v.want(c.Attacks() || !waits, id, "a card without damage never attacks, so use played")
	}
	p.onDice(v)
	for id, e := range named("enemies", p.Enemies) {
		p.validateEffects(v, id, holder{kind: "enemy"}, e.Effects)
		p.holdsPlace(v, id, e)
	}
}

// HoldsPlace refuses what a fixed enemy could never do.
func (p *Pack) holdsPlace(v *checks, id string, e Enemy) {
	if !e.Fixed {
		return
	}
	does := slices.Clone(e.Effects)
	for _, key := range e.Every() {
		for _, x := range p.Moves[key].All() {
			does = append(does, x.Does())
		}
	}
	for _, x := range does {
		v.want(x.When != "crossed", id, "nobody changes places with a fixed enemy, so crossed never happens to it")
		x = p.Meaning(x)
		v.want(!ActionOf(x.Op).One || x.Reaches() != "self", id, "it’s fixed, so it can’t "+x.Op+" itself")
	}
}

// OnDice checks what can go on a die and has effects.
func (p *Pack) onDice(v *checks) {
	for id, b := range named("bindings", p.Bindings) {
		v.want(b.Name != "" && p.says(b.Effects), id, "need a name, and an effect that players can read")
		p.validateEffects(v, id, holder{kind: "binding"}, b.Effects)
	}
	for id, x := range named("enchants", p.Enchants) {
		v.want(x.Name != "" && (x.Holds || p.says(x.Effects)), id, "need a name, and holds=true or an effect that players can read")
		p.validateEffects(v, id, holder{kind: "enchant"}, x.Effects)
		v.want(x.Holds || !slices.ContainsFunc(x.Effects, func(e Effect) bool { return e.When == "held" }), id, "held never happens without holds=true, because nobody can hold this die")
	}
}
