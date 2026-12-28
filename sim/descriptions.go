package sim

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Description keeps numbers and icons together so clients can lay out
// the same sentence without parsing English or Lua.
type Description []Span

type Span struct {
	Text       string `json:"text"`
	Icon       string `json:"icon,omitempty"`
	Unit       string `json:"unit,omitempty"` // spoken in place of the icon in plain text
	Boosted    bool   `json:"boosted,omitempty"`
	timing     bool   // a placed strike may land immediately
	base, hits int    // per-blow values before the player's bonuses
}

// String keeps quantities unambiguous when the client cannot draw icons.
func (d Description) String() string {
	var s strings.Builder
	for _, part := range d {
		s.WriteString(part.Text)
		if part.Unit != "" {
			s.WriteByte(' ')
			s.WriteString(part.Unit)
		}
	}
	return strings.ReplaceAll(s.String(), "\n", " ")
}

// descriptionReader can resolve the effects of an aura while loading Lua.
// The finished card only keeps the resulting spans.
type descriptionReader struct {
	*CardKind
	auras map[AuraID]Aura
}

// readDescription binds placeholders once, after the deeds and range
// effects have supplied their numbers. Older content keeps generated prose.
func (in *interpreter) readDescription(d *definition, card *CardKind) {
	if d.has("critical") && len(card.Range) == 0 {
		d.fail("critical needs range and in_range")
	}
	if d.has("description") {
		c := descriptionReader{card, in.auras}
		c.readTemplate(d, "description")
	}
}

// readTemplate shares placeholder validation between the two sections.
func (c descriptionReader) readTemplate(d *definition, field string) {
	text := strings.TrimSpace(d.text(field))
	if text == "" {
		d.fail("%s cannot be empty", field)
	}
	for text != "" {
		text = c.readPhrase(d, text)
	}
}

// readPhrase consumes literal prose and the next placeholder, if any.
func (c descriptionReader) readPhrase(d *definition, text string) string {
	before, rest, open := strings.Cut(text, "{")
	if strings.Contains(before, "}") {
		d.fail("unmatched } in description")
	}
	if before != "" {
		c.Description = append(c.Description, Span{Text: before})
	}
	if !open {
		return ""
	}
	key, after, closed := strings.Cut(rest, "}")
	if !closed {
		d.fail("unclosed placeholder in description")
		return ""
	}
	c.Description = append(c.Description, c.placeholder(d, key)...)
	if key == "range" && d.has("critical") {
		d.fail("critical already shows the range")
	}
	if key == "range" {
		c.Super = "" // the authored sentence already covers the extra effect
	}
	return after
}

// placeholder takes values from the same effects that the card executes.
func (c descriptionReader) placeholder(d *definition, key string) Description {
	if key == "timing" && c.strikes != nil {
		return Description{{Text: "next turn", timing: true}}
	}
	if key == "range" && len(c.Range) > 0 {
		return Description{{Text: zone{ranks: c.Range}.name()}}
	}
	if value := c.effectWords(key); value != nil {
		return value
	}
	d.fail("description has no value for {%s}", key)
	return nil
}

// effectWords looks up a quantity, either on the card or on an aura it grants.
func (c descriptionReader) effectWords(key string) Description {
	if key == "dodge_cost" {
		if cost := c.dodgeCap(); cost > 0 {
			return quantityWords(cost, SignExerting, "exertion")
		}
	}
	return c.valueNamed(key)
}

// dodgeCap follows the aura's effect so changing Weave in Lua also
// changes the cost on the card.
func (c descriptionReader) dodgeCap() int {
	for _, s := range slices.Concat(c.Signs...) {
		if !s.Coin {
			continue
		}
		if cost := c.auras[AuraID(s.Means)].strengthOf(beforeDodgeCost); cost > 0 {
			return cost
		}
	}
	return 0
}

// valueNamed matches the effect that supplies the number. A range bonus
// is introduced by SignSuper and applies only to the rest of its line.
func (c CardKind) valueNamed(key string) Description {
	if key == "" {
		return nil
	}
	for _, line := range c.Signs {
		if len(c.Critical) > 0 && len(line) > 0 && line[0].Means == SignSuper {
			continue // the lower section supplies its own quantities
		}
		if words := line.quantity(key); words != nil {
			return words
		}
	}
	return nil
}

// quantity keeps conditional bonuses distinct from ordinary effects of
// the same type, such as the extra block on Punch versus a plain Brace.
func (line Signs) quantity(key string) Description {
	var extra bool
	for _, s := range line {
		extra = extra || s.Means == SignSuper
		if words := s.describe(key, extra); words != nil {
			return words
		}
	}
	return nil
}

// describe fills in a key, if it's what this sign says. An aura's is how much of it someone gets.
func (s Sign) describe(key string, extra bool) Description {
	switch {
	case s.Coin && s.Means == key:
		return Description{{Text: strconv.Itoa(s.N)}}
	case s.Coin || descriptionKey(s) != key:
		return nil
	}
	words := describeValue(key, s)
	words[0].markBonus(extra)
	return words
}

// Exertion keeps its pip colour even for discounts and recovery earned
// by hitting a particular position. The bonus draw stays distinct.
func (s *Span) markBonus(inRange bool) {
	s.Boosted = s.Icon == SignBonusCard || (inRange && s.Icon != SignExerting)
}

func descriptionKey(s Sign) string {
	switch s.Means {
	case SignSweeping, SignDamaging:
		return "damage"
	case SignBreathing:
		if s.N > 0 {
			return "recover"
		}
	case SignExerting:
		if s.N < 0 {
			return "discount"
		}
	case SignBonusCard:
		return "bonus"
	case SignDragging:
		if s.N > 0 {
			return "pull"
		}
	case SignBlocking, SignHealing, SignDrawing, SignFinding, SignHurting, SignPushing, SignThreat:
		return s.Means
	}
	return ""
}

// describeValue uses the same small set of symbols across cards and abilities.
// Less familiar quantities keep their labels on the card.
func describeValue(key string, s Sign) Description {
	switch key {
	case "damage":
		return damageWords(s.N, max(1, s.Times))
	case "hurt":
		return quantityWords(s.N, SignDamaging, "damage")
	case "push", "pull":
		n := s.N
		if n == 0 {
			n = pushRanks
		}
		return Description{{Text: rankDistance(n)}}
	case "discount":
		return quantityWords(-s.N, SignExerting, "exertion")
	case "recover":
		return quantityWords(s.N, SignExerting, "exertion")
	case "draw", "bonus", "find":
		return drawWords(key, max(1, s.N))
	case "block":
		return quantityWords(s.N, SignBlocking, "block")
	case "heal":
		return quantityWords(s.N, SignHealing, "health")
	}
	return Description{{Text: fmt.Sprintf("%d %s", s.N, key)}}
}

// quantityWords stores the unit alongside the icon so each view uses one.
func quantityWords(n int, icon, unit string) Description {
	return Description{{Text: strconv.Itoa(n), Icon: icon, Unit: unit}}
}

func drawWords(key string, n int) Description {
	icon, unit := SignDrawing, "card"
	if key == "bonus" {
		icon, unit = SignBonusCard, "bonus card"
	}
	if n > 1 {
		unit += "s"
	}
	return quantityWords(n, icon, unit)
}

func damageWords(base, hits int) Description {
	value := Span{Icon: SignDamaging, Unit: "damage", base: base, hits: hits}
	value.damage(0, 0)
	return Description{value}
}

// damage distinguishes a bonus consumed by the first hit from one that
// applies to every blow. Keep even a long flurry compact.
func (s *Span) damage(first, later int) {
	s.Boosted = s.Boosted || first > 0 || later > 0
	s.Text = strconv.Itoa(s.base + first)
	switch {
	case s.hits <= 1:
	case first == later:
		s.Text = fmt.Sprintf("%d×%d", s.hits, s.base+first)
	case s.hits == 2:
		s.Text += fmt.Sprintf("+%d", s.base+later)
	default:
		s.Text += fmt.Sprintf("+%d×%d", s.hits-1, s.base+later)
	}
}

// Describe uses the same bonuses as combat. The target's own effects and
// remaining health are accounted for separately by Forecast when aiming.
func (f *Fight) Describe(card Card) (words Description) {
	f.imbuing(card, func() { words = f.describe(card) })
	return words
}

func (f *Fight) describe(card Card) Description {
	k := f.Kind(card)
	words := k.Words()
	if k.Negative() && k.attack() {
		words = append(Description{{Text: "Deal "}}, damageWords(f.ask(beforeStuck), 1)...)
		words = append(words, Span{Text: ". " + cmp.Or(k.Words().String(), k.Text)})
	}
	first, later := f.descriptionBonuses(card, k)
	immediate := k.Strikes() && !f.DelayedStrike(k)
	percent := f.attackScaling(card).total()
	if first == 0 && later == 0 && percent == 0 && !immediate {
		return words
	}
	return words.modified(first, later, percent, immediate)
}

// modified never edits the shared card definition or another card's preview.
func (words Description) modified(first, later, percent int, immediate bool) Description {
	words = slices.Clone(words)
	for i := range words {
		if words[i].hits > 0 {
			base := words[i].base
			words[i].damage(first+percentOf(base+first, percent), later+percentOf(base+later, percent))
		}
		if words[i].timing && immediate {
			words[i].Text = "now"
		}
	}
	return words
}

func (f *Fight) descriptionBonuses(card Card, k CardKind) (int, int) {
	if k.strikes != nil {
		n := f.strikeBonus().total()
		return n, n
	}
	if !k.attack() {
		return 0, 0
	}
	first := f.attackBonus(card)
	return first.total(), f.laterBonus(card, first).total()
}

// against uses the real hits on this enemy, including vulnerability and
// shelter. When the card repeats, show each activation's first set of blows
// once. The separate HP forecast covers both activations and any reactions.
func (c CardKind) against(events []Event, who Subject, card Card) Description {
	words := slices.Clone(c.Words())
	i := slices.IndexFunc(words, func(s Span) bool { return s.hits > 0 })
	if i < 0 {
		return nil
	}
	value := words[i]
	var hits []int
	for _, e := range events {
		if e.Kind == EnemyHurt && e.Who == who && e.Card == card {
			hits = append(hits, e.Amount)
		}
	}
	if len(hits) == 0 {
		return nil
	}
	words[i] = value.aimed(hits[:min(value.hits, len(hits))])
	return words
}

// aimed keeps an unequal first hit distinct. If the target falls early,
// never promise the remaining blows.
func (s Span) aimed(hits []int) Span {
	s.hits = len(hits)
	s.damage(hits[0]-s.base, hits[len(hits)-1]-s.base)
	if !slices.ContainsFunc(hits[1:], func(n int) bool { return n != hits[len(hits)-1] }) {
		return s
	}
	var numbers []string
	for _, hit := range hits {
		numbers = append(numbers, strconv.Itoa(hit))
	}
	s.Text = strings.Join(numbers, "+")
	return s
}
