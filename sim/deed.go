package sim

import (
	"cmp"
	"slices"
)

// A Deed is one thing that can happen, such as damage(4) or draw(1). A card's on_use is a
// list of them, and so is whatever an effect or an enemy's move does at a moment.
//
// It only holds what a file asked for. Everything else about it is worked out from that:
// deed_kinds.go has what each kind does, how to say it, and how to show it. So anything can read
// a deed without running it.
type Deed struct {
	Do     string     `json:"do"` // what it's called in Lua
	Amount quantity   `json:"amount,omitzero"`
	Times  int        `json:"times,omitempty"`  // how many blows
	Type   DamageType `json:"type,omitempty"`   // of damage
	Aura   AuraID     `json:"aura,omitempty"`   // what it gives someone
	Term   Term       `json:"term,omitzero"`    // how long that's for, or nothing for as long as usual
	Card   CardID     `json:"card,omitempty"`   // what it adds to your cards
	Effect EffectID   `json:"effect,omitempty"` // what it cures
	Enemy  EnemyID    `json:"enemy,omitempty"`  // who it brings

	Ranks    span `json:"ranks,omitzero"`     // the ones it reaches, or swaps
	Distance Rank `json:"distance,omitempty"` // how far it moves someone, or 0 for a push that doesn't say
	Allow    bool `json:"allow,omitempty"`    // it moves someone even if they're Immobilized

	Target   string        `json:"target,omitempty"` // one of aims, if it isn't who you'd expect
	Check    RuleCondition `json:"check,omitzero"`   // what has to be true, or nothing if it always happens
	Instead  int           `json:"instead,omitempty"`
	Discount discount      `json:"discount,omitzero"` // for the cards it gives you

	// What it puts on your dice. dice_enchanting.go explains these.
	Enchantment EnchantmentID `json:"enchantment,omitempty"`
	Dice        string        `json:"dice,omitempty"`     // which ones
	OneSide     bool          `json:"one_side,omitempty"` // and not the whole die

	Delay delaying `json:"delay,omitzero"`
}

// quantity is how much of something there is: a number, times anything that isn't always
// the same. A formula works out the whole thing, and Fixed is only what it multiplies by.
type quantity struct {
	Fixed   int        `json:"fixed,omitempty"`
	Formula *Formula   `json:"formula,omitempty"`
	By      []relative `json:"by,omitempty"`
}

// relative is a number that depends on the moment.
type relative string

const (
	byStrength relative = "n"    // how strong the effect is, for every stack
	bySize     relative = "size" // moments says what this is for each one
)

func (q quantity) in(m moment) int {
	n := q.Fixed
	for _, by := range q.By {
		if by == byStrength {
			n *= m.amount
		} else {
			n *= m.size
		}
	}
	return n
}

func (q quantity) resolve(f *Fight, m moment) int {
	if m.instead > 0 {
		return m.instead
	}
	if q.Formula != nil {
		return q.Formula.resolve(f, m, "", "")
	}
	return q.in(m)
}

// kind is everything that's the same for every deed with this name.
func (d Deed) kind() *deedKind { return deeds[d.Do] }

// run does every deed in a list. Earlier hits are remembered by who was hit, and not by rank,
// so following a push never gives an aura to whoever took their place.
func (m *moment) run(f *Fight, who Subject, list []Deed) {
	for _, d := range list {
		start := len(f.events)
		d.happen(f, who, *m)
		if d.kind().blow && (m.card || len(list) > 1) {
			m.remember(f.events[start:], f.causeNow())
		}
	}
}

// passes checks what has to be true, just before it would happen. Skipping a deed leaves later
// ones alone, so a list can respond to what its earlier deeds did. One with a different
// amount for when it's true always happens.
func (d Deed) passes(f *Fight, m *moment) bool {
	if d.Check.Op == "" {
		return true
	}
	ok := d.Check.matches(f, *m, "")
	if ok {
		m.instead = d.Instead
	}
	return ok || d.Instead > 0
}

// happen does it to whoever it's for.
func (d Deed) happen(f *Fight, who Subject, m moment) {
	if !d.passes(f, &m) {
		return
	}
	// A sweep's original group is one application. Resolve the amount
	// once against the selected subject, as older implicit calls do.
	if d.Target == "" || d.Target == "aimed" {
		d.act(f, who, m)
		return
	}
	// Find everyone first, before a reaction can move or defeat them.
	for _, target := range m.targets(f, d.Target, d.Ranks) {
		if i := f.enemyNumbered(target); i >= 0 {
			one := m
			one.them, one.at, one.hit = target, f.Enemies[i].At, []Subject{target}
			d.act(f, who, one)
		}
	}
}

// act does nothing if there's nothing to do it with.
func (d Deed) act(f *Fight, who Subject, m moment) {
	n, do := 0, d.kind().do
	if d.Amount.Fixed > 0 {
		if n = d.Amount.resolve(f, m); n <= 0 {
			return
		}
	}
	if do != nil {
		do(f, who, m, d, n)
	}
}

// to is who it happens to. Reading something about an enemy needs you to aim at one, even if
// the rest is for you.
func (d Deed) to() receiver {
	aim, aimed := d.aim()
	switch {
	case d.readsTarget():
		return toThem
	case aimed && !aim.NeedsEnemy, d.swapsRanks():
		return toYou
	}
	return d.kind().whom
}

func (d Deed) aim() (ActionTarget, bool) {
	return find(aims, func(a ActionTarget) bool { return a.ID == d.Target })
}

// Reach is how many ranks it reaches without you aiming it, or 0 if you have to.
func (d Deed) Reach() int {
	if aim, aimed := d.aim(); aimed {
		return countIf(!aim.NeedsEnemy, d.Ranks.size())
	}
	return countIf(d.kind().reachesRanks(), d.Ranks.size())
}

// Hits is how many blows it is to each enemy, or 0 if it isn't one.
func (d Deed) Hits() int { return countIf(d.kind().blow, max(1, d.Times)) }

// hitsRanks is whether it damages everyone in some ranks, and not whoever you aim at.
func (d Deed) hitsRanks() bool { return d.kind().blow && d.Reach() > 0 }

// depends identifies effects whose price depends on runtime state.
// Explicit selected and aimed applications retain the static pricing
// of their equivalent single-target and shared-sweep forms.
func (d Deed) depends() bool {
	return d.Amount.Formula != nil || d.Check.Op != "" || d.Discount.By > 0 || d.Delay.unusual() ||
		d.Target != "" && (d.Do != "apply" || d.Target != "selected" && d.Target != "aimed")
}

// blinds is whether it makes someone's attack miss.
func (d Deed) blinds(c *content) bool { return c.auras[d.Aura].listensFor(beforeHurting, theyHave) }

// timed is whether it only works on someone who's about to attack, because it only Blinds
// them for this turn.
func (d Deed) timed(c *content) bool {
	return d.Do == "apply" && d.blinds(c) && d.Term.Turns == 1
}

// measures is what it reads about the fight.
func (d Deed) measures() []string {
	var keys []string
	if d.Amount.Formula != nil {
		keys = append(keys, d.Amount.Formula.Value)
	}
	if d.Check.Op != "" {
		keys = append(keys, d.Check.Value)
	}
	return keys
}

// uses is every number it takes from the moment.
func (d Deed) uses() []relative {
	return slices.Concat(d.Amount.By, collect(d.measures(), func(key string) (relative, bool) {
		by, ok := map[string]relative{"strength": byStrength, "size": bySize}[key]
		return by, ok
	}))
}

func (d Deed) readsTarget() bool { return slices.ContainsFunc(d.measures(), requiresTarget) }

// hidden leaves the deed in the action list for targeting, pricing and play.
// Omit the whole phrase or sign group, including any targets or joiners.
func (d Deed) hidden(c *content) bool {
	return d.Aura != "" && c.auras[d.Aura].Hidden
}

// says is how a card says it. The ones that only happen at a moment have nothing to say.
func (d Deed) says(c *content) (string, bool) {
	say := d.kind().say
	if say == nil {
		return "", false
	}
	if d.hidden(c) {
		return "", true
	}
	text := say(c, d)
	if aim, aimed := d.aim(); aimed {
		text += " (" + pick(aim.ID == "ranks", d.Ranks.String(), aim.words) + ")"
	}
	return text, true
}

// signs is how anything says it without words. It's usually one line, and nothing if there's
// nothing worth saying.
func (d Deed) signs(s signing) []Signs {
	if show := d.kind().show; show != nil && !d.hidden(s.content) {
		return show(s, d)
	}
	return nil
}

// planned is whether an enemy's plan can say it in one of these ways. It can't if how much
// isn't known until it happens, because a plan has to say.
func (d Deed) planned(say wording) bool {
	return say != nil && (len(d.Amount.By) == 0 || d.kind().vague)
}

// hurts is how a plan says it, when it's what comes of getting past your block. The loader
// has made sure that it can.
func (d Deed) hurts(c *content) string { return d.kind().hits(c, d) }

// lands is the same, when it happens either way.
func (d Deed) lands(c *content) string { return d.kind().lands(c, d) }

// checkNames looks for whatever it gives out or looks for.
func (d Deed) checkNames(c *content) error {
	k := d.kind()
	err := cmp.Or(checkEach(k.Args, func(arg ActionArg) error {
		if named := namedBy[arg.Kind]; named != nil {
			return named(c, d)
		}
		return nil
	}), checkEach(d.measures(), c.checkBasis))
	if err != nil || k.check == nil {
		return err
	}
	return k.check(c, d)
}

// namedBy is how to look for each kind of thing that a deed can name.
var namedBy = map[string]func(*content, Deed) error{
	"aura": func(c *content, d Deed) error {
		a, ok := c.auras[d.Aura]
		return invalidIf(!ok || a.private, "there's no aura called %q", d.Aura)
	},
	"negative_card": func(c *content, d Deed) error {
		return invalidIf(!c.cards[d.Card].Negative(), "there's no negative card called %q", d.Card)
	},
	"card": func(c *content, d Deed) error {
		k := c.cards[d.Card]
		return invalidIf(!k.yours() || k.Name == "", "there's no card called %q that could be yours", d.Card)
	},
	"enchantment": func(c *content, d Deed) error {
		_, ok := c.enchantments[d.Enchantment]
		return invalidIf(!ok, "there's no enchantment called %q", d.Enchantment)
	},
	"effect": func(c *content, d Deed) error {
		return invalidIf(!c.hasEffect(d.Effect), "there's no effect called %q", d.Effect)
	},
	"enemy": func(c *content, d Deed) error {
		_, ok := c.enemies[d.Enemy]
		return invalidIf(!ok, "there's no enemy called %q", d.Enemy)
	},
}

// deals is the card of yours it puts in your hand.
func (d Deed) deals() CardID { return pick(d.kind().deals, d.Card, "") }

// shuffled is the cards it puts in your deck before a fight.
func (d Deed) shuffled() []CardID {
	if d.Do != "shuffle_in" {
		return nil
	}
	return slices.Repeat([]CardID{d.Card}, d.Amount.Fixed)
}
