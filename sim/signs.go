package sim

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Everything says what it does twice: in words, and in signs. Both are written from the
// same Lua, so they can't disagree. This file is the signs.

// Sign is one thing that can be said without words: what it means, and how much of it. It
// never says what it looks like, because that's up to whatever's showing the game.
type Sign struct {
	Means string `json:"means"`           // one of the words below, or the ID of an aura or a card
	N     int    `json:"n,omitempty"`     // 0 if it has no number
	Plus  bool   `json:"plus,omitempty"`  // it's on top of something, so it's +3 and not 3
	Times int    `json:"times,omitempty"` // how many times, if it's more than once
	Coin  bool   `json:"coin,omitempty"`  // it's an aura, so it stays on someone
	Good  bool   `json:"good,omitempty"`  // for whoever has it
	Turns int    `json:"turns,omitempty"` // how long it lasts, or 0 if time doesn't end it
	Until Until  `json:"until,omitempty"` // what else ends it, if anything does
	On    holder `json:"on,omitempty"`    // whose side it's on, if it's an aura and that's known
}

// Signs is a line of them, read from left to right.
type Signs []Sign

// What a sign can mean, apart from an aura.
const (
	// These join others together.
	SignThen = "then"
	SignOr   = "or"
	SignNo   = "no"

	// What happens to someone.
	SignDamaging  = "damage"
	SignShooting  = "shot" // damage from anywhere in the line
	SignSweeping  = "sweep"
	SignTwice     = "twice"
	SignBlocking  = "block"
	SignHealing   = "heal"
	SignHurting   = "hurt"
	SignDying     = "death"
	SignBreaking  = "break"
	SignDelaying  = "delay"
	SignMissing   = "miss"
	SignDodged    = "dodge"
	SignPushing   = "push"
	SignDragging  = "drag"
	SignSwapping  = "swap"
	SignStepping  = "step"
	SignRetreats  = "retreat"
	SignSummoning = "summon"
	SignEveryone  = "others"
	SignReeling   = "reeling"
	SignPreparing = "prepare"
	SignThrough   = "through" // an attack gets past your block
	SignSuper     = "super"   // they're in the ranks it's super effective in

	// Your breath, and time.
	SignExerting   = "exertion"
	SignBreathing  = "breath"
	SignOverexerts = "overexert"
	SignLocking    = "lock"
	SignEnding     = "end_turn"
	SignLater      = "later"
	SignEachTurn   = "each_turn"
	SignStarting   = "start"
	SignQuickly    = "quick"

	// Cards.
	SignAnyCard    = "card"
	SignAttackCard = "attack_card"
	SignBadCard    = "bad_card"
	SignDrawing    = "draw"
	SignBonusCard  = "bonus"
	SignFinding    = "find"
	SignClearing   = "clear"
	SignDiscarding = "drop"
	SignChaining   = "chain"
	SignHoldingOn  = "held"

	// The board.
	SignDanger     = "danger"
	SignThreat     = "threat"
	SignItems      = "items"
	SignCamping    = "camp"
	SignGoingDown  = "stairs"
	SignLearning   = "memories"
	SignStar       = "star"
	SignFragment   = "fragment"
	SignImbuing    = "imbue" // a slot for one
	SignSlot       = "bag"   // for equipment
	SignForgetting = "forget"
	SignCollar     = "collar"
	SignResting    = "rest"
	SignGrowing    = "grow"
	SignYou        = "you"
	SignThem       = "them"
)

// meanings is all of those, so that a mistake in a Lua file can be found.
var meanings = []string{
	SignThen, SignOr, SignNo, SignDamaging, SignShooting, SignSweeping, SignTwice, SignBlocking, SignHealing, SignHurting, SignDying, SignBreaking, SignDelaying, SignMissing, SignDodged,
	SignPushing, SignDragging, SignSwapping, SignStepping, SignRetreats, SignSummoning, SignEveryone, SignReeling, SignPreparing, SignThrough, SignSuper, SignExerting, SignBreathing,
	SignOverexerts, SignLocking, SignEnding, SignLater, SignEachTurn, SignStarting, SignQuickly, SignAnyCard, SignAttackCard, SignBadCard, SignDrawing, SignBonusCard, SignFinding,
	SignClearing, SignDiscarding, SignChaining, SignHoldingOn, SignDanger, SignThreat, SignItems, SignCamping, SignGoingDown, SignLearning, SignCollar, SignResting, SignGrowing,
	SignYou, SignThem, SignStar, SignFragment, SignImbuing, SignSlot, SignForgetting,
}

// Meanings is every word that a sign can use, for checking that they can all be drawn.
func Meanings() []string { return slices.Clone(meanings) }

// means is a line made of words with no numbers.
func means(words ...string) Signs {
	return project(words, func(w string) Sign { return Sign{Means: w} })
}

// signNames is what the player calls a sign, if its own word isn't plain enough.
var signNames = map[string]string{
	SignBadCard:    "negative card",
	SignBreathing:  "exertion back",
	SignDiscarding: "discard",
	SignEveryone:   "everyone else",
	SignReeling:    "off balance",
	SignShooting:   "ranged damage",
	SignStepping:   "move",
	SignSuper:      "in range",
	SignThrough:    "past block",
}

// String is how to say it to someone who can't see it.
func (s Sign) String(cat *Catalog) string {
	text := cmp.Or(signNames[s.Means], strings.ReplaceAll(s.Means, "_", " "))
	if s.Coin {
		text = "(" + strings.ToLower(AuraID(s.Means).Kind(cat).Name)
	}
	if n := s.Number(); n != "" && s.Coin {
		text += " " + n
	} else if n != "" {
		text = n + " " + text
	}
	if s.Times > 1 {
		text += fmt.Sprintf(" x%d", s.Times)
	}
	if s.Turns > 0 {
		text += fmt.Sprintf(", turns: %d", s.Turns)
	}
	if s.Coin {
		text += ")"
	}
	return text
}

// Number is how to write how much of it there is, or nothing if it doesn't say.
func (s Sign) Number() string {
	switch {
	case s.N == 0:
		return ""
	case s.Plus && s.N > 0:
		return "+" + strconv.Itoa(s.N)
	}
	return strconv.Itoa(s.N)
}

func (line Signs) String(cat *Catalog) string {
	var words []string
	for _, s := range line {
		if s.Means == SignThen {
			words = append(words, ">")
			continue
		}
		words = append(words, s.String(cat))
	}
	return strings.Join(words, " ")
}

// signing is what a deed needs to know to say itself in signs.
type signing struct {
	*content
	strength int // of the effect it's part of, if it is
}

func (in *interpreter) signing() signing { return signing{content: &in.content} }

// amount is nothing if it isn't known until it happens.
func (s signing) amount(q quantity) int {
	if q.calc != nil {
		return 0
	}
	// Size is unknown until the moment occurs, so leave it at zero.
	return q.in(moment{amount: s.strength})
}

// show is how a deed says itself in signs: usually one line, and never none unless there's
// nothing worth saying.
type show func(signing) []Signs

// signs is for a deed that's only one of them, and a number.
func signs(what string, q ...quantity) show {
	return func(s signing) []Signs {
		sign := Sign{Means: what}
		if len(q) > 0 {
			sign.N = s.amount(q[0])
		}
		return []Signs{{sign}}
	}
}

// several leaves the number out if there's only one, because the sign's enough.
func several(what string, q quantity) show {
	return func(s signing) []Signs {
		n := s.amount(q)
		if n == 1 {
			n = 0
		}
		return []Signs{{{Means: what, N: n}}}
	}
}

// showing is for one that never has a number.
func showing(words ...string) show {
	return func(signing) []Signs { return []Signs{means(words...)} }
}

// coins is for a deed that gives out an aura.
func (it gift) coins(on holder) show {
	return func(s signing) []Signs {
		coin := s.auras[it.aura].Sign(max(1, s.amount(it.n)), it.term)
		coin.On = on
		return []Signs{{coin}}
	}
}

// curing is getting rid of whatever has an effect. It shows the aura that's named after it.
func curing(id EffectID) show {
	return func(s signing) []Signs {
		a, named := s.auras[AuraID(id)]
		if !named || a.Hidden {
			return []Signs{means(SignClearing)}
		}
		return []Signs{{{Means: SignNo}, {Means: string(a.ID), Coin: true, Good: !a.bad()}}}
	}
}

// Sign is an aura as a coin. Its number is the first of its effects to have one, with every
// stack counted. It says how long it's for, or how long it usually is if you don't.
func (a Aura) Sign(stacks int, t Term) Sign {
	if a.Hidden {
		return Sign{}
	}
	t = t.or(a.usual)
	return Sign{Means: string(a.ID), Coin: true, Good: !a.bad(), N: a.Strength(stacks), Turns: t.Turns, Until: t.Until}
}

// Strength lets the builder check for a numeric effect even when the
// player sees no coin for this aura.
func (a Aura) Strength(stacks int) int {
	if p, ok := find(a.parts, part.counts); ok {
		return p.strength * min(stacks, a.MaxStacks)
	}
	return 0
}

// stacksIn is how many stacks a coin stands for.
func (a Aura) stacksIn(s Sign) int {
	if p, ok := find(a.parts, part.counts); ok {
		return max(1, s.N/p.strength)
	}
	return 1
}

// counts is whether the player's told how strong it is.
func (p part) counts() bool { return strings.Contains(p.Effect.text, "{n}") }

// bad is for whoever has it.
func (a Aura) bad() bool {
	return a.harms || slices.ContainsFunc(a.parts, func(p part) bool { return p.harms })
}

// linesOf is what a list of deeds does. What's done to them shares a line, a coin gets its
// own, and so does each thing that's for you.
func (s signing) linesOf(all []deed) []Signs {
	var w signWriter
	for _, d := range all {
		for _, line := range d.showOn(s) {
			w.add(line, d.to == toThem && !line.hasCoin())
		}
	}
	return w.lines
}

// signWriter knows whether more could go on the end of the last line.
type signWriter struct {
	lines []Signs
	open  bool
}

func (w *signWriter) add(line Signs, joins bool) {
	if w.open && joins {
		last := len(w.lines) - 1
		w.lines[last] = slices.Concat(w.lines[last], line)
	} else {
		w.lines = append(w.lines, line)
	}
	w.open = joins
}

func (line Signs) hasCoin() bool {
	return slices.ContainsFunc(line, func(s Sign) bool { return s.Coin })
}

func (d deed) showOn(s signing) []Signs {
	if d.show == nil || d.hidden(s.content) {
		return nil
	}
	return d.show(s)
}

// inOne is the same, but all on one line, for after a moment's sign.
func (s signing) inOne(all []deed) Signs { return slices.Concat(s.linesOf(all)...) }

// when is a list that only happens at a moment.
func (s signing) when(moment Signs, all []deed) []Signs {
	does := s.inOne(all)
	if len(does) == 0 {
		return nil
	}
	return []Signs{slices.Concat(moment, means(SignThen), does)}
}

// momentSigns is how to say when something happens. The ones left out happen as soon as
// someone has the aura, or are too rare to have a sign.
var momentSigns = map[When]Signs{
	onApplied: means(SignStarting), onTurn: means(SignEachTurn), onTimeUp: means(SignLater),
	onDeath: means(SignDying), onHurting: means(SignThrough), onMiss: means(SignMissing), onLand: nil,
	onFightStart: means(SignStarting), onAttack: means(SignAttackCard), onBlow: means(SignDamaging), onBreak: means(SignBreaking),
	onBlind: means(SignMissing), onDodge: means(SignDodged), onHurt: means(SignHurting), onUnhurt: means(SignNo, SignHurting),
	onGuarded: means(SignBlocking), onMoved: means(SignStepping),
	onKill: means(SignDying), onHit: means(SignDamaging), onPush: means(SignPushing), onCollide: means(SignPushing), onChain: means(SignChaining), onFinisher: means(SignBonusCard),
	onClear: means(SignBadCard, SignClearing), onOverexert: means(SignOverexerts), onWait: means(SignNo, SignAnyCard), onStrike: means(SignLater), onPlay: means(SignAnyCard),
}

// statSigns is how to say that something adds to a number in the rules.
var statSigns = map[Stat]func(n int) Signs{
	DamageDealt:    plus(nil, SignDamaging),
	DamageTaken:    plus(nil, SignHurting),
	DamageStopped:  func(n int) Signs { return Signs{{Means: SignHurting, N: -n}} },
	DamageReturned: plus(means(SignHurting), SignDamaging),
	ExtraTurns:     plus(nil, SignDelaying),
	FewerTurns:     func(n int) Signs { return Signs{{Means: SignDelaying, N: -n}} },
	BreathGained:   plus(nil, SignBreathing),
	BreathLost:     func(n int) Signs { return Signs{{Means: SignBreathing, N: -n}} },
	MaxHealthLost:  func(n int) Signs { return Signs{{Means: SignHealing, N: -n}} },
}

// plus is so much more of something, whenever something else is true.
func plus(when Signs, what string) func(int) Signs {
	return func(n int) Signs {
		more := Signs{{Means: what, N: n, Plus: true}}
		if when == nil {
			return more
		}
		return slices.Concat(when, means(SignThen), more)
	}
}

// signs is everything an effect does, at a strength.
func (p part) signs(c *content, stacks int, on holder) []Signs {
	if !p.only.counts(on) {
		return nil
	}
	s := signing{c, p.strength * stacks}
	if p.own != nil {
		return p.own.at(s.strength)
	}
	if p.rule != nil {
		return p.rule.signs(c, s.strength)
	}
	var lines []Signs
	if add, ok := statSigns[p.adds]; ok {
		lines = append(lines, add(s.strength))
	}
	if p.keepsUp != "" && !c.auras[p.keepsUp].Hidden { // how much depends on the fight, so it isn't known yet
		coin := c.auras[p.keepsUp].Sign(1, Term{})
		coin.N, coin.On = 0, on
		lines = append(lines, Signs{coin})
	}
	for _, r := range p.rewords {
		lines = append(lines, r.signs())
	}
	return append(lines, p.atMoments(s)...)
}

// atMoments is what it does whenever something happens.
func (p part) atMoments(s signing) []Signs {
	var lines []Signs
	for _, k := range moments {
		if when, ok := momentSigns[k.when]; ok {
			lines = append(lines, s.when(when, p.does[k.when])...)
		}
	}
	return lines
}

// signs is what an aura does, spelled out. Sign is only its name.
func (a Aura) signs(c *content, stacks int, on holder) []Signs {
	if a.Hidden {
		return nil
	}
	var lines []Signs
	for _, p := range a.parts {
		lines = append(lines, p.signs(c, min(stacks, a.MaxStacks), on)...)
	}
	if n := len(a.shuffled()) * stacks; n > 0 {
		lines = append(lines, Signs{{Means: SignBadCard, N: n, Plus: true}})
	}
	return lines
}

// Signs is what an aura does, with every stack counted.
func (a AuraOn) Signs(cat *Catalog) []Signs { return a.signs(&cat.content, a.Stacks, a.on) }

// ownSigns are typed into a Lua file, for something that a script does, or that only the
// rules know about. An "n" in one is how strong it is.
type ownSigns []string

func (own ownSigns) at(n int) []Signs {
	var lines []Signs
	for _, text := range own {
		if line, err := readSigns(text, n); err == nil { // or it's already been reported
			lines = append(lines, line)
		}
	}
	return lines
}

// readSigns reads a line such as "5 danger > 2 items".
func readSigns(text string, n int) (Signs, error) {
	var line Signs
	number, plus := 0, false
	for _, word := range strings.Fields(strings.ReplaceAll(text, ">", SignThen)) {
		if at, ok := asNumber(word, n); ok {
			number, plus = at, strings.HasPrefix(word, "+")
			continue
		}
		if !slices.Contains(meanings, word) {
			return nil, fmt.Errorf("there's no sign called %q", word)
		}
		line = append(line, Sign{Means: word, N: number, Plus: plus})
		number, plus = 0, false
	}
	if len(line) == 0 || number != 0 {
		return nil, fmt.Errorf("%q doesn't say what there is", text)
	}
	return line, nil
}

// asNumber reads 3, +3, -3, or the same with an n.
func asNumber(word string, n int) (int, bool) {
	sign := 1
	if strings.HasPrefix(word, "-") {
		sign = -1
	}
	digits := strings.TrimLeft(word, "+-")
	if digits == "n" {
		return sign * n, true
	}
	at, err := strconv.Atoi(digits)
	return sign * at, err == nil
}

// signsIn reads signs that were typed in.
func (d *definition) signsIn(field string) ownSigns {
	own := ownSigns(d.list(field))
	for _, text := range own {
		if _, err := readSigns(text, 1); err != nil {
			d.fail("%s: %v", field, err)
		}
	}
	return own
}
