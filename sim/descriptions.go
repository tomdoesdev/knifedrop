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
	Image      string     `json:"image,omitempty"` // project artwork, with Text as its plain alternative
	key        string     // live placeholder, never included in player output
	Text       string     `json:"text"`
	Icon       string     `json:"icon,omitempty"`
	Unit       string     `json:"unit,omitempty"` // spoken in place of the icon in plain text
	Boosted    bool       `json:"boosted,omitempty"`
	timing     bool       // a placed strike may land immediately
	base, hits int        // per-blow values before the player's bonuses
	kind       DamageType // so nothing says it would reduce true damage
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

// readDescription binds the authored sentence once, after the deeds and
// range effects have supplied their numbers. Older cards use generated prose.
func (in *interpreter) readDescription(d *definition, c *CardKind) {
	d.reject(d.has("critical") && len(c.Range) == 0, "critical needs range and in_range")
	if d.has("description") {
		c.Description = in.caption(d, "description", c)
		// The compiled spans include spoken units and image alternatives.
		// Keep an authored short version when the two surfaces differ.
		if c.Negative() && !d.has("text") {
			c.Text = c.Description.String()
		}
	}
}

// caption shares the same placeholder vocabulary between the main sentence
// and the critical caption. Each section sees only its own effects.
func (in *interpreter) caption(d *definition, field string, c *CardKind) Description {
	text := strings.TrimSpace(d.text(field))
	d.reject(text == "", "%s cannot be empty", field)
	text, err := in.withStrengths(text)
	d.reject(err != nil, "%s: %v", field, err)
	values := in.quantities(c)
	var words Description
	for text != "" {
		before, rest, open := captionLiteral(d, text)
		if before != "" {
			words = append(words, Span{Text: before})
		}
		if !open {
			break
		}
		key, after, closed := strings.Cut(rest, "}")
		if !closed {
			d.fail("unclosed placeholder in description")
			break
		}
		words = append(words, in.captionSpan(d, c, values, key))
		text = after
	}
	d.reject(countLive(words) > 64, "use at most 64 live values per description")
	return words
}

// Doubling either brace quotes it in prose. Scan only literal text so
// a closing token next to an escaped brace still ends at the first }.
func captionLiteral(d *definition, text string) (string, string, bool) {
	var literal strings.Builder
	for {
		i := strings.IndexAny(text, "{}")
		if i < 0 {
			literal.WriteString(text)
			return literal.String(), "", false
		}
		literal.WriteString(text[:i])
		brace := text[i]
		text = text[i+1:]
		if len(text) == 0 || text[0] != brace {
			d.reject(brace == '}', "unmatched } in description")
			return literal.String(), text, true
		}
		literal.WriteByte(brace)
		text = text[1:]
	}
}

func (c *CardKind) placeholder(d *definition, values map[string]Span, key string) Span {
	value, ok := values[key]
	d.reject(!ok, "description has no value for {%s}", key)
	if key == "range" {
		d.reject(d.has("critical"), "critical already shows the range")
		c.Super = "" // the authored sentence already covers the extra effect
	}
	return value
}

// quantities indexes the first matching sign, as duplicate effects can have
// different amounts. Dodge cost belongs to the granted aura, even if that
// grant appears in the separate critical caption.
func (in *content) quantities(c *CardKind) map[string]Span {
	values := map[string]Span{}
	if c.strikes != nil {
		values["timing"] = Span{Text: "next turn", timing: true}
	}
	c.nameRanks(values)
	for _, line := range c.Signs {
		critical := len(c.Critical) > 0 && len(line) > 0 && line[0].Means == SignSuper
		if !critical {
			indexLine(values, line)
		}
	}
	c.typeDamage(values)
	if cost := in.dodgeCost(c); cost > 0 {
		values["dodge_cost"] = captionNumber(cost, SignExerting, "exertion")
	}
	return values
}

// nameRanks says where a card works, and where it works best.
func (c *CardKind) nameRanks(values map[string]Span) {
	for key, ranks := range map[string][]Rank{"range": c.Range, onlyRanks: c.OnlyRanks} {
		if len(ranks) > 0 {
			values[key] = Span{Text: zone{ranks: ranks}.name()}
		}
	}
}

// typeDamage says what kind of damage the card's sentence is about.
func (c *CardKind) typeDamage(values map[string]Span) {
	hit, hits := values["damage"]
	a, typed := find(c.Acts, func(a Act) bool { return a.Deed.Type != "" })
	if hits && typed {
		hit.kind = a.Deed.Type
		values["damage"] = hit
	}
}

func (in *content) dodgeCost(c *CardKind) int {
	for _, s := range slices.Concat(c.Signs...) {
		if !s.Coin {
			continue
		}
		if cost := in.auras[AuraID(s.Means)].strengthOf(beforeDodgeCost, youHave); cost > 0 {
			return cost
		}
	}
	return 0
}

func indexLine(values map[string]Span, line Signs) {
	extra := false
	for _, s := range line {
		extra = extra || s.Means == SignSuper
		key, value := s.quantity(extra)
		if _, found := values[key]; !found && key != "" {
			values[key] = value
		}
	}
}

// Exertion retains its own colour even when earned by hitting a particular rank.
func (s Sign) quantity(extra bool) (string, Span) {
	if s.Coin {
		return s.Means, Span{Text: strconv.Itoa(s.N)}
	}
	key, value := s.amountWords()
	value.Boosted = value.Icon == SignBonusCard || (extra && value.Icon != SignExerting)
	return key, value
}

// Keep the placeholder and its representation together so that adding a
// sign never requires synchronizing two switches.
func (s Sign) amountWords() (string, Span) {
	n := s.N
	switch s.Means {
	case SignSweeping, SignDamaging:
		return "damage", damageWords(n, max(1, s.Times))
	case SignHurting:
		return s.Means, captionNumber(n, SignDamaging, "damage")
	case SignBreathing, SignExerting, SignRolling:
		return payWords(s.Means, n)
	case SignDragging:
		if n > 0 {
			return "pull", Span{Text: plural("rank")(n)}
		}
	case SignPushing:
		return s.Means, Span{Text: plural("rank")(cmp.Or(n, pushRanks))}
	case SignDrawing, SignFinding:
		return s.Means, drawWords(n, SignDrawing, "card")
	case SignBonusCard:
		return "bonus", drawWords(n, SignBonusCard, "bonus card")
	case SignBlocking:
		return s.Means, captionNumber(n, s.Means, "block")
	case SignHealing:
		return s.Means, captionNumber(n, s.Means, "health")
	case SignThreat:
		return s.Means, Span{Text: fmt.Sprintf("%d %s", n, s.Means)}
	}
	return "", Span{}
}

// payWords is for what you pay for cards with.
func payWords(means string, n int) (string, Span) {
	switch {
	case means == SignBreathing && n > 0:
		return "recover", captionNumber(n, SignExerting, "exertion")
	case means == SignExerting && n < 0:
		return "discount", captionNumber(-n, SignExerting, "exertion")
	case means == SignRolling && n > 0:
		return "roll", Span{Text: fmt.Sprintf("%d more %s", n, pick(n == 1, "die", "dice"))}
	}
	return "", Span{}
}

func captionNumber(n int, icon, unit string) Span {
	return Span{Text: strconv.Itoa(n), Icon: icon, Unit: unit}
}

func drawWords(n int, icon, unit string) Span {
	if n > 1 {
		unit += "s"
	}
	return captionNumber(max(1, n), icon, unit)
}

func damageWords(base, hits int) Span {
	value := Span{Icon: SignDamaging, Unit: "damage", base: base, hits: hits}
	value.damage(0, 0)
	return value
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
	k := f.kind(card)
	words := k.Words()
	if k.Negative() && k.Play != nil {
		original := card.kind(f.Catalog)
		words = append(slices.Clone(words), Span{Text: " " + cmp.Or(original.Description.String(), original.Text)})
	}
	first, later := f.descriptionBonuses(card, k)
	immediate := k.Strikes() && !f.DelayedStrike(k)
	each := func(base, bonus int, t DamageType) int { return base + bonus }
	if k.attack() {
		percent := f.attackScaling(card).total()
		each = func(base, bonus int, t DamageType) int {
			n := base + bonus
			return f.weakened(You, Sum{{N: n + percentOf(n, percent)}}, t).total()
		}
	}
	return f.liveWords(card, words.modified(first, later, each, immediate))
}

// modified never edits the shared card definition or another card's preview.
// each is what one blow comes to.
func (words Description) modified(first, later int, each func(base, bonus int, t DamageType) int, immediate bool) Description {
	words = slices.Clone(words)
	for i := range words {
		if words[i].hits > 0 {
			base, kind := words[i].base, words[i].kind
			words[i].damage(each(base, first, kind)-base, each(base, later, kind)-base)
			first = later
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
	hits := collect(events, func(e Event) (int, bool) {
		return e.Amount, e.Kind == EnemyHurt && e.Who == who && e.Card.Num == card.Num
	})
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
	numbers := project(hits, strconv.Itoa)
	s.Text = strings.Join(numbers, "+")
	return s
}

// CaptionKeys is the insertion menu for this star. Use precisely the
// signs that the loader binds in each of the two independent captions.
func (cat *Catalog) CaptionKeys(c CardKind) ([]string, []string) {
	keys := cat.quantities(&c)
	var extra []Signs
	for _, line := range c.Signs {
		if len(line) > 0 && line[0].Means == SignSuper {
			extra = append(extra, line)
		}
	}
	if len(c.Critical) > 0 {
		delete(keys, "range")
	}
	return every(keys), every(cat.quantities(&CardKind{Signs: extra}))
}

func (in *interpreter) captionSpan(d *definition, c *CardKind, values map[string]Span, key string) Span {
	if p, ok := in.placeholders[key]; ok {
		return p.span()
	}
	return c.placeholder(d, values, key)
}
